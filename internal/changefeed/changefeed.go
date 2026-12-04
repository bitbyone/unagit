// Package changefeed keeps what changed lately in every working copy on
// disk - a repository's clone, its worktrees, a merge request's branch -
// for the Changes tab of Repositories: the newest commits of each, and
// what is not committed yet. It is a cache, changes.json beside the
// indexes, so the tab shows at once and only what moved is read again:
// a look at a copy is two quiet gits (Print), and only a copy whose look
// changed is read whole (Read).
//
// Each commit and each change not committed keeps when unagit first saw
// it (Seen), which is what "since your last visit" goes by: a commit an
// agent made an hour ago is news the first time unagit sees it, whatever
// its date says. Nothing here draws anything or asks a server.
package changefeed

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/tobola/unagit/internal/gitx"
	"github.com/tobola/unagit/internal/index"
)

// Version goes up when a field is added that an older cache cannot have.
const Version = 1

// The most commits a copy keeps, and how far back they go.
const (
	MostCommits = 20
	Since       = 30 * 24 * time.Hour
)

// Copy is a working copy: the repository it is of, where it is, and what
// it is there - "clone", "worktree", a merge request's "!12".
type Copy struct {
	Instance string `json:"instance"`
	Path     string `json:"path"`
	Dir      string `json:"dir"`
	Where    string `json:"where"`
}

// Commit is one commit of a copy's branch.
type Commit struct {
	SHA      string    `json:"sha"`
	Subject  string    `json:"subject"`
	Author   string    `json:"author"`
	At       time.Time `json:"at"`
	Seen     time.Time `json:"seen"`
	Unpushed bool      `json:"unpushed,omitempty"`
	Files    int       `json:"files,omitempty"`
	Added    int       `json:"added,omitempty"`
	Deleted  int       `json:"deleted,omitempty"`
}

// State is a copy as it was last read.
type State struct {
	Copy
	Branch  string   `json:"branch,omitempty"`
	Commits []Commit `json:"commits,omitempty"`
	// Files, Added and Deleted are what is not committed: the files, and
	// the lines that differ from HEAD.
	Files   int `json:"files,omitempty"`
	Added   int `json:"added,omitempty"`
	Deleted int `json:"deleted,omitempty"`
	// Changed is when what is not committed was last seen to change,
	// Edited the newest of its files' times on disk.
	Changed time.Time `json:"changed,omitzero"`
	Edited  time.Time `json:"edited,omitzero"`
	// Refs and Work are the two halves of the look that read it: where
	// the refs point, and what is not committed.
	Refs string    `json:"refs,omitempty"`
	Work string    `json:"work,omitempty"`
	Read time.Time `json:"read"`
}

// Feed is the cache: every copy's state, by its directory.
type Feed struct {
	Version int              `json:"version"`
	Copies  map[string]State `json:"copies"`
}

// Load reads the cache; a missing file, or one an older unagit wrote, is
// an empty feed.
func Load(path string) Feed {
	f, err := index.Load[Feed](path)
	if err != nil || f.Version != Version || f.Copies == nil {
		return Feed{Version: Version, Copies: map[string]State{}}
	}
	return f
}

// Save writes it whole.
func Save(path string, f Feed) error {
	f.Version = Version
	return index.Save(path, f)
}

// Look is what a copy looks like from outside, cheaply: where its refs
// point, and what is not committed with each file's time and size on
// disk, so a file an agent keeps writing to is a new look each time.
type Look struct {
	Refs, Work string
	Edited     time.Time
	Files      int
}

// Print looks at a copy: two gits, both without git's optional locks, so
// looking often never gets in the way of an agent's git.
func Print(g *gitx.Git, dir string) (Look, error) {
	status, err := g.Run(dir, "--no-optional-locks", "status", "--porcelain=v1", "-z", "-b", "--untracked-files=all")
	if err != nil {
		return Look{}, err
	}
	refs, err := g.Run(dir, "for-each-ref", "--format=%(objectname) %(refname)", "refs/heads", "refs/remotes")
	if err != nil {
		return Look{}, err
	}
	var look Look
	var work strings.Builder
	fields := strings.Split(status, "\x00")
	for i := 0; i < len(fields); i++ {
		f := fields[i]
		if strings.HasPrefix(f, "## ") {
			// The branch line says what is out: a ref move of its own.
			refs = f + "\n" + refs
			continue
		}
		if len(f) < 4 {
			continue
		}
		path := f[3:]
		if f[0] == 'R' || f[0] == 'C' {
			i++
		}
		look.Files++
		work.WriteString(f)
		if info, err := os.Lstat(filepath.Join(dir, path)); err == nil {
			fmt.Fprintf(&work, " %d %d", info.ModTime().UnixNano(), info.Size())
			if info.ModTime().After(look.Edited) {
				look.Edited = info.ModTime()
			}
		}
		work.WriteByte('\n')
	}
	look.Refs, look.Work = refs, work.String()
	return look, nil
}

// Read reads a copy whole after its look changed: its branch, its newest
// commits, what is not committed. prev is what was read before, had says
// there was something; now is when this is read, the Seen of whatever is
// new. A copy read the first time sees its commits when they were made.
func Read(g *gitx.Git, c Copy, look Look, prev State, had bool, now time.Time) (State, error) {
	st := State{Copy: c, Refs: look.Refs, Work: look.Work, Read: now, Edited: look.Edited}
	st.Branch = g.CurrentBranch(c.Dir)
	if !had || prev.Refs != look.Refs {
		commits, err := readCommits(g, c.Dir, now)
		if err != nil {
			return prev, err
		}
		seen := map[string]time.Time{}
		for _, old := range prev.Commits {
			seen[old.SHA] = old.Seen
		}
		for i := range commits {
			switch at, ok := seen[commits[i].SHA]; {
			case ok:
				commits[i].Seen = at
			case had:
				commits[i].Seen = now
			default:
				commits[i].Seen = commits[i].At
			}
		}
		st.Commits = commits
	} else {
		st.Commits = prev.Commits
	}
	if look.Files == 0 {
		return st, nil
	}
	if had && prev.Work == look.Work {
		st.Files, st.Added, st.Deleted, st.Changed = prev.Files, prev.Added, prev.Deleted, prev.Changed
		return st, nil
	}
	changes, err := g.Changes(c.Dir)
	if err != nil {
		return prev, err
	}
	st.Files = len(changes)
	for _, ch := range changes {
		st.Added += ch.Added
		st.Deleted += ch.Deleted
	}
	st.Changed = look.Edited
	if had || st.Changed.IsZero() {
		st.Changed = now
	}
	return st, nil
}

var shortstat = regexp.MustCompile(`(\d+) files? changed(?:, (\d+) insertions?\(\+\))?(?:, (\d+) deletions?\(-\))?`)

// readCommits are the newest commits of what is checked out, along its
// first parents - a merge is one commit of the branch, not every commit
// it brought - each with what it changed and whether it is pushed.
func readCommits(g *gitx.Git, dir string, now time.Time) ([]Commit, error) {
	out, err := g.Run(dir, "--no-optional-locks", "log", "-n", strconv.Itoa(MostCommits), "--first-parent",
		"--since="+now.Add(-Since).Format(time.RFC3339), "--shortstat", "--format=%x1e%H%x1f%aN%x1f%ct%x1f%s", "HEAD")
	if err != nil {
		// A repository with no commit yet has nothing to say.
		if strings.Contains(err.Error(), "does not have any commits") || strings.Contains(err.Error(), "bad default revision") {
			return nil, nil
		}
		return nil, err
	}
	local := g.LocalCommits(dir)
	var commits []Commit
	for _, record := range strings.Split(out, "\x1e") {
		head, stat, _ := strings.Cut(strings.TrimSpace(record), "\n")
		f := strings.SplitN(head, "\x1f", 4)
		if len(f) < 4 {
			continue
		}
		unix, _ := strconv.ParseInt(f[2], 10, 64)
		c := Commit{SHA: f[0], Author: f[1], At: time.Unix(unix, 0), Subject: f[3], Unpushed: local[f[0]]}
		if m := shortstat.FindStringSubmatch(stat); m != nil {
			c.Files, _ = strconv.Atoi(m[1])
			c.Added, _ = strconv.Atoi(m[2])
			c.Deleted, _ = strconv.Atoi(m[3])
		}
		commits = append(commits, c)
	}
	return commits, nil
}

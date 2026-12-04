package gitx

import (
	"sort"
	"strconv"
	"strings"
)

// What a commit, or a run of them, changed - or everything from a commit
// to the working tree - file by file, as the Changes dialog lists what is
// not committed: the internal diff viewer reads these where Hunk is not
// wanted. Nothing here changes anything.

// CommitParent is what a commit is measured from: its first parent, or
// the empty tree for a root commit.
func (g *Git) CommitParent(dir, sha string) string {
	if parent, err := g.out(dir, "rev-parse", "--verify", "--quiet", sha+"^"); err == nil && strings.TrimSpace(parent) != "" {
		return strings.TrimSpace(parent)
	}
	return emptyTree
}

// rangeArgs are a diff from one revision to another, or to the working
// tree when to is "".
func rangeArgs(from, to string) []string {
	if to == "" {
		return []string{from}
	}
	return []string{from, to}
}

// RangeChanges are the files that differ between two revisions, or
// between a revision and the working tree when to is "", with their
// lines counted. Files git does not track are not among them.
func (g *Git) RangeChanges(dir, from, to string) ([]Change, error) {
	args := append([]string{"--no-optional-locks", "diff", "--name-status", "-z", "-M", "--no-ext-diff"}, rangeArgs(from, to)...)
	out, err := g.Run(dir, args...)
	if err != nil {
		return nil, err
	}
	var changes []Change
	fields := strings.Split(out, "\x00")
	for i := 0; i+1 < len(fields); i++ {
		status := fields[i]
		if status == "" {
			continue
		}
		c := Change{Path: fields[i+1]}
		i++
		switch status[0] {
		case 'R':
			c.Kind, c.From = Renamed, c.Path
			if i+1 < len(fields) {
				c.Path = fields[i+1]
				i++
			}
		case 'C':
			c.Kind = Added
			if i+1 < len(fields) {
				c.Path = fields[i+1]
				i++
			}
		case 'A':
			c.Kind = Added
		case 'D':
			c.Kind = Deleted
		case 'U':
			c.Kind = Conflicted
		default:
			c.Kind = Modified
		}
		changes = append(changes, c)
	}
	counts := g.rangeCounts(dir, from, to)
	for i := range changes {
		n := counts[changes[i].Path]
		changes[i].Added, changes[i].Deleted, changes[i].Binary = n.added, n.deleted, n.binary
	}
	sort.SliceStable(changes, func(i, j int) bool { return changes[i].Path < changes[j].Path })
	return changes, nil
}

type lineCount struct {
	added, deleted int
	binary         bool
}

// rangeCounts are git's numstat of a range, by the path a file has at its
// end.
func (g *Git) rangeCounts(dir, from, to string) map[string]lineCount {
	args := append([]string{"--no-optional-locks", "diff", "--numstat", "-z", "-M", "--no-ext-diff"}, rangeArgs(from, to)...)
	out, _ := g.Run(dir, args...)
	counts := map[string]lineCount{}
	fields := strings.Split(out, "\x00")
	for i := 0; i < len(fields); i++ {
		parts := strings.SplitN(fields[i], "\t", 3)
		if len(parts) < 3 {
			continue
		}
		path := parts[2]
		// A rename leaves the path empty and gives both ends after it.
		if path == "" && i+2 < len(fields) {
			path = fields[i+2]
			i += 2
		}
		added, errA := strconv.Atoi(parts[0])
		deleted, errD := strconv.Atoi(parts[1])
		counts[path] = lineCount{added, deleted, errA != nil || errD != nil}
	}
	return counts
}

// RangeDiff is the unified diff of one file of a range.
func (g *Git) RangeDiff(dir, from, to string, c Change) (string, error) {
	args := append([]string{"--literal-pathspecs", "diff", "--no-color", "--no-ext-diff", "-M"}, rangeArgs(from, to)...)
	args = append(args, "--")
	return g.Run(dir, append(args, c.paths()...)...)
}

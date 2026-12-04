package ui

import (
	"strings"

	"github.com/tobola/unagit/internal/gitx"
)

// unagit's own diff viewer is the Changes dialog read-only: what a commit
// changed, a run of commits, a branch since its base, a review's whole
// merge request - the files on the left, the diff of the one under the
// cursor on the right, as the Changes dialog draws what is not committed.
// Nothing is committed, rolled back or deleted from it. It stands in for
// Hunk wherever Hunk is turned off or not installed (useHunk): every "in
// Hunk" action opens it then, so turning the integration off is how it is
// chosen.

// diffPart is one working tree's share of what the viewer shows: from one
// revision to another, or to the working tree when to is "" - its new
// files too where untracked says so. prefix puts its paths under its
// folder in a grouped worktree.
type diffPart struct {
	git       *gitx.Git
	dir       string
	prefix    string
	from, to  string
	untracked bool
}

// useHunk says whether the diffs go to Hunk: the integration on and Hunk
// installed. Otherwise they are unagit's own.
func (a *App) useHunk() bool {
	if !a.hunkOn() {
		return false
	}
	_, err := a.executable("hunk")
	return err == nil
}

// readOnly says the dialog is the diff viewer.
func (v *changesView) readOnly() bool { return len(v.place.diff) > 0 }

// showDiffView opens the viewer on what parts changed; back is where Esc
// goes.
func (a *App) showDiffView(title, dir string, parts []diffPart, back func()) {
	if len(parts) == 0 {
		a.note("nothing has changed here")
		return
	}
	a.showChanges(changesPlace{dir: dir, title: title, diff: parts, back: back})
}

// readDiffParts lists the files of every part, each under its prefix.
func readDiffParts(parts []diffPart) ([]gitx.Change, error) {
	var all []gitx.Change
	for _, p := range parts {
		changes, err := p.git.RangeChanges(p.dir, p.from, p.to)
		if err != nil {
			return nil, err
		}
		if p.untracked && p.to == "" {
			now, err := p.git.Changes(p.dir)
			if err == nil {
				for _, c := range now {
					if !c.Versioned() {
						changes = append(changes, c)
					}
				}
			}
		}
		for _, c := range changes {
			c.Path = p.prefix + c.Path
			if c.From != "" {
				c.From = p.prefix + c.From
			}
			all = append(all, c)
		}
	}
	return all, nil
}

// partOf is the part a file of the viewer is from, and the file as that
// part's git knows it.
func (v *changesView) partOf(c gitx.Change) (diffPart, gitx.Change) {
	for _, p := range v.place.diff {
		if p.prefix == "" || strings.HasPrefix(c.Path, p.prefix) {
			c.Path = strings.TrimPrefix(c.Path, p.prefix)
			c.From = strings.TrimPrefix(c.From, p.prefix)
			return p, c
		}
	}
	return v.place.diff[0], c
}

// rangeDiff is the diff of one file of the viewer.
func (v *changesView) rangeDiff(c gitx.Change) (string, error) {
	p, own := v.partOf(c)
	if !own.Versioned() {
		return p.git.ChangeDiff(p.dir, own)
	}
	return p.git.RangeDiff(p.dir, p.from, p.to, own)
}

// rangePatch is the diffs of files of the viewer, one patch.
func (v *changesView) rangePatch(changes []gitx.Change) (string, error) {
	var patch strings.Builder
	for _, c := range changes {
		d, err := v.rangeDiff(c)
		if err != nil {
			return "", err
		}
		patch.WriteString(d)
	}
	return patch.String(), nil
}

// showCommitView opens the viewer on what one commit changed, measured
// from its first parent.
func (a *App) showCommitView(repo, dir, sha, subject string, back func()) {
	go func() {
		from := gitx.New("", nil).CommitParent(dir, sha)
		a.tv.QueueUpdateDraw(func() {
			title := shortSHA(sha) + " " + subject
			if repo != "" {
				title = repo + " · " + title
			}
			a.showDiffView(title, dir, []diffPart{{git: gitx.New("", nil), dir: dir, from: from, to: sha}}, back)
		})
	}()
}

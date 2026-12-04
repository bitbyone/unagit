package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

// readFeedNow has every copy looked at now, after a look already under
// way, and waits for it.
func readFeedNow(t *testing.T, a *App) {
	t.Helper()
	started, done := false, false
	waitEditorState(t, a, func() bool {
		if !started && !a.loadFeed().reading {
			started = true
			a.readFeed(func() { done = true })
		}
		return done
	})
}

// TestChangesShowsWhatWasDoneInTheClones: ] shows what changed in every
// clone - its commits, and what it has not committed - newest first; what
// came while the tab was away is counted after Repositories and set apart
// under "since your last visit"; Enter has a commit's files, s its diff in
// unagit's own viewer, and [ the list again.
func TestChangesShowsWhatWasDoneInTheClones(t *testing.T) {
	t.Parallel()
	a, sc := newTestApp(t)
	resizeApp(a, sc, 180, 44)
	waitFor(t, a, sc, "acme/gateway")
	p := newRealProject(t, a, "acme/gateway")
	commitIn(t, p.clone, "b.txt", "Count requests per client")
	p.rescan()
	readFeedNow(t, a)

	typeRunes(sc, "]")
	waitFor(t, a, sc, "Changes []]")
	waitFor(t, a, sc, "Count requests per client")
	waitFor(t, a, sc, "WHERE")

	// Something written in the clone shows as work not committed.
	must(t, os.WriteFile(filepath.Join(p.clone, "a.txt"), []byte("an agent was here\n"), 0o644))
	readFeedNow(t, a)
	waitFor(t, a, sc, "1 file not committed")

	// Away from the tab, a commit is news: counted after Repositories.
	typeRunes(sc, "2")
	waitFor(t, a, sc, "Rate limiting")
	time.Sleep(10 * time.Millisecond)
	commitIn(t, p.clone, "c.txt", "Refill the bucket lazily")
	readFeedNow(t, a)
	waitFor(t, a, sc, "Repositories [1]  "+glyphDot+"1")

	// Back, it stands above the line, and the count is gone.
	typeRunes(sc, "1")
	waitFor(t, a, sc, "since your last visit")
	text := a.screenText(sc)
	if lineOf(text, "Refill the bucket lazily") > lineOf(text, "since your last visit") ||
		lineOf(text, "Count requests per client") < lineOf(text, "since your last visit") {
		t.Fatalf("the new commit is not above the line and the old under it:\n%s", text)
	}
	if strings.Contains(strings.Split(text, "\n")[0], glyphDot+"1") {
		t.Fatalf("the count stayed on the tab while it is in front:\n%s", text)
	}

	// Enter: the commit's files; s: its diff, read-only.
	selectFeedRow(t, a, "Refill the bucket lazily")
	sc.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	waitFor(t, a, sc, "FILES (2)")
	waitFor(t, a, sc, "c.txt")
	typeRunes(sc, "s")
	waitFor(t, a, sc, "Diff · acme/gateway")
	waitFor(t, a, sc, "c.txt +1")
	waitFor(t, a, sc, "+ an agent was here")
	if strings.Contains(a.screenText(sc), "to commit") {
		t.Fatalf("the commit's diff offers to commit:\n%s", a.screenText(sc))
	}
	assertLegible(t, a, sc, "a commit's diff")
	sc.InjectKey(tcell.KeyEsc, 0, tcell.ModNone)
	waitGone(t, a, sc, "Diff · acme/gateway")
	assertLegible(t, a, sc, "Changes")

	typeRunes(sc, "[")
	waitFor(t, a, sc, "REPOSITORY")
	waitGone(t, a, sc, "since your last visit")
}

// selectFeedRow puts the cursor on the row of Changes that says what.
func selectFeedRow(t *testing.T, a *App, what string) {
	t.Helper()
	waitEditorState(t, a, func() bool {
		p := a.projectsPane
		for row := 1; row < p.table.GetRowCount(); row++ {
			if i, ok := p.table.GetCell(row, 0).GetReference().(int); ok {
				if r, ok := a.feedAt(i); ok && r.commit != nil && r.commit.Subject == what {
					p.focusTable()
					p.table.Select(row, 0)
					return true
				}
			}
		}
		return false
	})
}

// TestACommitOfTheLogIsDiffedWithoutHunk: without Hunk, d on a commit of
// the log is unagit's own viewer, read-only, and Esc is the log again.
func TestACommitOfTheLogIsDiffedWithoutHunk(t *testing.T) {
	t.Parallel()
	a, sc := newTestApp(t)
	resizeApp(a, sc, 160, 44)
	waitFor(t, a, sc, "acme/gateway")
	p := newRealProject(t, a, "acme/gateway")
	commitIn(t, p.clone, "b.txt", "Count requests per client")
	p.rescan()
	typeRunes(sc, "g")
	typeRunes(sc, "L")
	waitFor(t, a, sc, "Commit Log · acme/gateway (main)")
	waitFor(t, a, sc, "Count requests per client")
	typeRunes(sc, "d")
	waitFor(t, a, sc, "Diff · acme/gateway · ")
	waitFor(t, a, sc, "b.txt +1")
	waitFor(t, a, sc, "+ Count requests per client")
	sc.InjectKey(tcell.KeyEsc, 0, tcell.ModNone)
	waitFor(t, a, sc, "Commit Log · acme/gateway (main)")
}

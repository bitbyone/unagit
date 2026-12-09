package ui

import (
	"path/filepath"
	"testing"

	"github.com/gdamore/tcell/v2"

	"github.com/tobola/unagit/internal/workspace"
)

// TestAWorktreeIsPutTogetherARepositoryAtATime: New Worktree… names the
// folder, then takes each repository in on a branch it has - found by
// typing, a branch the clone has out refused - or on a new one typed in,
// lets a branch be changed and a repository left out, and makes the folder
// on the branches picked, the new one from the default.
func TestAWorktreeIsPutTogetherARepositoryAtATime(t *testing.T) {
	t.Parallel()
	a, sc, _ := newTestAppSrv(t)
	waitFor(t, a, sc, "acme/billing")
	gw := newRealProject(t, a, "acme/gateway")
	bl := newRealProject(t, a, "acme/billing")
	gitIn(t, gw.clone, "branch", "feat/a")
	gitIn(t, bl.clone, "branch", "feat/b")
	gitIn(t, bl.clone, "branch", "feat/c")
	gw.rescan()

	typeRunes(sc, ":")
	waitFor(t, a, sc, "Switch Theme…")
	typeRunes(sc, "new worktree")
	waitFor(t, a, sc, "New Worktree…")
	sc.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	waitFor(t, a, sc, "Folder name")
	typeRunes(sc, "both")
	pressButton(t, a, sc, currentForm(a), "Next")

	// Straight on to the first repository, typed into at once.
	waitFor(t, a, sc, "New worktree · both · add a repository")
	typeRunes(sc, "gateway")
	sc.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	waitFor(t, a, sc, "branch of acme/gateway")
	waitFor(t, a, sc, "out in the clone")
	typeRunes(sc, "main")
	sc.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	waitFor(t, a, sc, "out only once - pick another")
	sc.InjectKey(tcell.KeyEsc, 0, tcell.ModNone)
	waitGone(t, a, sc, "out only once - pick another")
	waitFor(t, a, sc, "branch of acme/gateway")
	// Esc with nothing typed goes to the list, walked with j: the forge's
	// branches, then the clone's own.
	sc.InjectKey(tcell.KeyEsc, 0, tcell.ModNone)
	waitFor(t, a, sc, "NORMAL   Enter pick")
	typeRunes(sc, "jj")
	sc.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	waitFor(t, a, sc, "New worktree · both · 1 repositories")
	waitFor(t, a, sc, "feat/a")

	add := func(repo, branch string, count string) {
		t.Helper()
		typeRunes(sc, "a")
		waitFor(t, a, sc, "add a repository")
		typeRunes(sc, repo)
		sc.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
		waitFor(t, a, sc, "branch of acme/"+repo)
		typeRunes(sc, branch)
		sc.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
		waitFor(t, a, sc, "both · "+count+" repositories")
	}
	add("billing", "feat/b", "2")

	// Enter changes the branch of the one under the cursor - the one added.
	sc.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	waitFor(t, a, sc, "branch of acme/billing")
	typeRunes(sc, "feat/c")
	sc.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	waitFor(t, a, sc, "feat/c")

	// x leaves it out; a takes it in again, on a new branch typed in.
	typeRunes(sc, "x")
	waitFor(t, a, sc, "both · 1 repositories")
	add("billing", "feat/fresh", "2")
	waitFor(t, a, sc, "new, from main")
	t.Log(a.screenText(sc))

	typeRunes(sc, "c")
	waitFor(t, a, sc, "created ")
	dir := filepath.Join(workspace.GroupsRoot(a.cfg.Root()), "both")
	for member, want := range map[string]string{"gateway": "feat/a", "billing": "feat/fresh"} {
		waitForWorktree(t, a, sc, filepath.Join(dir, member))
		if got := gitIn(t, filepath.Join(dir, member), "rev-parse", "--abbrev-ref", "HEAD"); got != want {
			t.Errorf("%s is on %q, not %s", member, got, want)
		}
	}
	if got := gitIn(t, bl.clone, "config", "branch.feat/fresh.unagitBase"); got != "main" {
		t.Errorf("the new branch says its base is %q", got)
	}
	g, err := workspace.ReadGroup(dir)
	must(t, err)
	if g.Branch != "" || len(g.Members) != 2 || g.Members[0].Base != "" || g.Members[1].Base != "main" {
		t.Errorf("the group says %+v", g)
	}
}

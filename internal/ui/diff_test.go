package ui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/tobola/unagit/internal/testenv"
)

// fakeHunk gives one app a hunk that writes down where it ran, with what, and
// the patch it was handed.
func fakeHunk(t *testing.T) (log string, prepare func(*App)) {
	t.Helper()
	dir := t.TempDir()
	log = filepath.Join(dir, "log")
	script := "#!/bin/sh\necho \"$PWD $*\" >> " + log + "\nif [ \"$1\" = patch ]; then cat \"$2\" >> " + log + "; fi\n"
	must(t, testenv.WriteScript(t, filepath.Join(dir, "hunk"), []byte(script)))
	return log, func(a *App) {
		a.findExecutable = func(name string) (string, error) {
			if name == "hunk" {
				return filepath.Join(dir, "hunk"), nil
			}
			return exec.LookPath(name)
		}
	}
}

func waitForLog(t *testing.T, log string, want ...string) string {
	t.Helper()
	deadline := time.Now().Add(patience)
	for time.Now().Before(deadline) {
		data, _ := os.ReadFile(log)
		ok := true
		for _, w := range want {
			ok = ok && strings.Contains(string(data), w)
		}
		if ok {
			return string(data)
		}
		time.Sleep(50 * time.Millisecond)
	}
	data, _ := os.ReadFile(log)
	t.Fatalf("hunk was not run with %q; it saw:\n%s", want, data)
	return ""
}

// TestDShowsTheChangesInHunk: with the integration on, D runs hunk diff in
// a clone, and a grouped worktree's repositories as one patch; off, it is
// unagit's own viewer.
func TestDShowsTheChangesInHunk(t *testing.T) {
	t.Parallel()
	log, prepare := fakeHunk(t)
	a, sc, _ := newTestAppSrv(t, prepare)
	gw, _, form := markBoth(t, a, sc)

	// The group first, made the usual way.
	typeRunes(sc, "feat/look")
	waitFor(t, a, sc, "feat-look")
	pressButton(t, a, sc, form, "Create")
	waitFor(t, a, sc, "created ")
	dir := filepath.Join(a.cfg.Root(), ".unagit", "groups", "feat-look")
	must(t, os.WriteFile(filepath.Join(dir, "gateway", "a.txt"), []byte("changed\n"), 0o644))
	must(t, os.WriteFile(filepath.Join(dir, "billing", "new.txt"), []byte("new\n"), 0o644))

	// On by default, since hunk is installed; turned off, D is unagit's
	// own diff viewer: both repositories' files, each under its folder,
	// the new one too.
	off := false
	onLoop(a, func() bool { a.cfg.Integrations.Hunk = &off; return true })
	typeRunes(sc, "D")
	waitFor(t, a, sc, "Diff · ")
	waitFor(t, a, sc, "gateway")
	waitFor(t, a, sc, "new.txt")
	waitFor(t, a, sc, "+ changed")
	sc.InjectKey(tcell.KeyEsc, 0, tcell.ModNone)
	waitGone(t, a, sc, "Diff · ")
	onLoop(a, func() bool { a.cfg.Integrations.Hunk = nil; return true })

	typeRunes(sc, "D")
	got := waitForLog(t, log, "patch", "+++ b/gateway/a.txt", "+++ b/billing/new.txt")
	if !strings.Contains(got, "feat-look patch") {
		t.Errorf("hunk did not run in the group's folder:\n%s", got)
	}

	// A clone: hunk diff, in the clone.
	must(t, os.WriteFile(filepath.Join(gw.clone, "a.txt"), []byte("edited\n"), 0o644))
	typeRunes(sc, "1")
	waitFor(t, a, sc, "REPOSITORY")
	typeRunes(sc, "g")
	typeRunes(sc, "D")
	waitForLog(t, log, gw.clone+" diff")
}

// TestIntegrationsKeepTheCardInView: on a short terminal the cards that do not
// fit are left out, so the one with the cursor is whole and nothing is drawn
// over the frame.
func TestIntegrationsKeepTheCardInView(t *testing.T) {
	t.Parallel()
	for _, size := range []struct{ w, h int }{{160, 44}, {100, 30}, {80, 26}} {
		t.Run(fmt.Sprintf("%dx%d", size.w, size.h), func(t *testing.T) {
			a, sc := newTestApp(t)
			waitFor(t, a, sc, "acme/gateway")
			resizeApp(a, sc, size.w, size.h)
			openSection(t, a, sc, sectionIntegrations)
			focusCard(t, a, sc, "Hunk")
			// Hunk's own line: the Incomm card says "e toggle" as well.
			waitFor(t, a, sc, "Reviews changes in")
			text := a.screenText(sc)
			for _, want := range []string{"Hunk", "Reviews changes in", "c check"} {
				if !strings.Contains(text, want) {
					t.Errorf("%q is not on screen:\n%s", want, text)
				}
			}
			lines := strings.Split(text, "\n")
			// The panel's bottom border is the last line but the status line.
			if last := lines[len(lines)-3]; !strings.Contains(last, "╰") {
				t.Errorf("the frame's bottom is drawn over:\n%s", text)
			}
			assertLegible(t, a, sc, "the Hunk card")
		})
	}
}

// TestAltDShowsEverythingSinceTheBase: D is what is not committed; Alt-D
// goes straight to the whole branch since its base, the commits and the
// edits together, with no list to choose from.
func TestAltDShowsEverythingSinceTheBase(t *testing.T) {
	t.Parallel()
	log, prepare := fakeHunk(t)
	a, sc, _ := newTestAppSrv(t, prepare)
	waitFor(t, a, sc, "acme/gateway")
	p := newRealProject(t, a, "acme/gateway")
	dir := p.worktree("feat/x")
	gitIn(t, p.clone, "config", "branch.feat/x.unagitBase", "main")
	commitIn(t, dir, "x.txt", "Add the thing")
	sha := gitIn(t, dir, "rev-parse", "HEAD")
	must(t, os.WriteFile(filepath.Join(dir, "a.txt"), []byte("edited\n"), 0o644))
	p.rescan()
	typeRunes(sc, "3")
	waitFor(t, a, sc, "feat/x")
	// The row is visible before its base has been read from git. B needs
	// that answer; the remote column says it is ready.
	waitFor(t, a, sc, "no upstream")

	typeRunes(sc, "D")
	got := waitForLog(t, log, " diff")
	waitFocus(t, a, func() bool { return !a.screen.(*quietScreen).suspended.Load() })
	if strings.Contains(got, sha) {
		t.Errorf("D went further than what is not committed: %s", got)
	}

	typeRunes(sc, "B")
	got = waitForLog(t, log, dir+" diff ")
	if strings.Contains(a.screenText(sc), "Show in Hunk") {
		t.Errorf("B still asks:\n%s", a.screenText(sc))
	}
	base := gitIn(t, dir, "merge-base", "HEAD", "origin/main")
	if !strings.Contains(got, base) && !strings.Contains(got, "origin/main") {
		t.Errorf("B did not measure from the base: %s", got)
	}
}

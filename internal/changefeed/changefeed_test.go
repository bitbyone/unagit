package changefeed

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/tobola/unagit/internal/gitx"
)

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func write(t *testing.T, dir, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestACopyIsReadAgainOnlyWhenItsLookChanges: the first read sees the
// commits when they were made; a commit made after is seen when it is
// read, with what it changed; a file written is news, again when it is
// written again; and a look that did not change is the same look.
func TestACopyIsReadAgainOnlyWhenItsLookChanges(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")
	write(t, dir, "a.txt", "one\n")
	git(t, dir, "add", "a.txt")
	git(t, dir, "commit", "-qm", "First")
	g := gitx.New("", nil)
	c := Copy{Instance: "gl", Path: "acme/api", Dir: dir, Where: "clone"}

	look, err := Print(g, dir)
	if err != nil {
		t.Fatal(err)
	}
	first := time.Now()
	st, err := Read(g, c, look, State{}, false, first)
	if err != nil {
		t.Fatal(err)
	}
	if st.Branch != "main" || len(st.Commits) != 1 || st.Commits[0].Subject != "First" || !st.Commits[0].Seen.Equal(st.Commits[0].At) {
		t.Fatalf("the first read: %+v", st)
	}
	if !st.Commits[0].Unpushed || st.Files != 0 {
		t.Fatalf("a commit no remote has is unpushed, and nothing is uncommitted: %+v", st)
	}
	again, _ := Print(g, dir)
	if again != look {
		t.Fatal("nothing changed and the look did")
	}

	write(t, dir, "b.txt", "two\nthree\n")
	git(t, dir, "add", "b.txt")
	git(t, dir, "commit", "-qm", "Second")
	write(t, dir, "a.txt", "one\nmore\n")
	look, _ = Print(g, dir)
	now := first.Add(time.Minute)
	st, err = Read(g, c, look, st, true, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Commits) != 2 || st.Commits[0].Subject != "Second" || !st.Commits[0].Seen.Equal(now) || st.Commits[0].Files != 1 || st.Commits[0].Added != 2 {
		t.Fatalf("the new commit: %+v", st.Commits)
	}
	if !st.Commits[1].Seen.Equal(st.Commits[1].At) {
		t.Fatalf("the old commit's seen changed: %+v", st.Commits[1])
	}
	if st.Files != 1 || st.Added != 1 || !st.Changed.Equal(now) {
		t.Fatalf("what is not committed: %+v", st)
	}

	// Written again, the same file is news again.
	time.Sleep(20 * time.Millisecond)
	write(t, dir, "a.txt", "one\nmore\nand more\n")
	look2, _ := Print(g, dir)
	if look2.Work == look.Work || look2.Refs != look.Refs {
		t.Fatal("a file written again is not a new look of the work alone")
	}
	later := now.Add(time.Minute)
	st, _ = Read(g, c, look2, st, true, later)
	if st.Added != 2 || !st.Changed.Equal(later) || !st.Commits[0].Seen.Equal(now) {
		t.Fatalf("written again: %+v", st)
	}
}

func TestTheFeedIsKeptAndAnOlderOneDropped(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "changes.json")
	f := Load(path)
	f.Copies["/x"] = State{Copy: Copy{Dir: "/x"}, Files: 2}
	if err := Save(path, f); err != nil {
		t.Fatal(err)
	}
	if got := Load(path); got.Copies["/x"].Files != 2 {
		t.Fatalf("read back %+v", got)
	}
	if err := os.WriteFile(path, []byte(`{"version":0,"copies":{"/x":{}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := Load(path); len(got.Copies) != 0 {
		t.Fatalf("an older cache was kept: %+v", got)
	}
}

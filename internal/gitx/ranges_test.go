package gitx

import (
	"strings"
	"testing"
)

// TestACommitsChangesAreListedAndDiffed: what a commit changed, file by
// file with its lines counted, a rename as one file; its diff of one; the
// root commit measured from the empty tree; and from a commit to the
// working tree, what is not committed too.
func TestACommitsChangesAreListedAndDiffed(t *testing.T) {
	t.Parallel()
	clone := changesFixture(t)
	g := New("", nil)
	sh(t, clone, "commit", "-qam", "Every kind")
	sha := strings.TrimSpace(sh(t, clone, "rev-parse", "HEAD"))
	changes, err := g.RangeChanges(clone, g.CommitParent(clone, sha), sha)
	must(t, err)
	var got []string
	for _, c := range changes {
		got = append(got, c.Path+"<"+c.From+">"+string("MADRCU"[c.Kind]))
	}
	if want := "a.txt<>M added.txt<>A gone.txt<>D new.txt<old.txt>R"; strings.Join(got, " ") != want {
		t.Fatalf("the commit's files:\n got %s\nwant %s", strings.Join(got, " "), want)
	}
	if changes[0].Added != 1 || changes[0].Deleted != 1 {
		t.Errorf("a.txt is counted %+v", changes[0])
	}
	diff, err := g.RangeDiff(clone, g.CommitParent(clone, sha), sha, changes[3])
	if err != nil || !strings.Contains(diff, "rename from old.txt") {
		t.Errorf("the rename's diff: %v\n%s", err, diff)
	}
	root := strings.TrimSpace(sh(t, clone, "rev-list", "--max-parents=0", "HEAD"))
	if from := g.CommitParent(clone, root); from != emptyTree {
		t.Errorf("the root commit is measured from %s", from)
	}
	write(t, clone, "a.txt", "changed again\n")
	since, err := g.RangeChanges(clone, root, "")
	must(t, err)
	diff, err = g.RangeDiff(clone, root, "", Change{Path: "a.txt"})
	if err != nil || !strings.Contains(diff, "+changed again") || len(since) == 0 {
		t.Errorf("from the root to the working tree: %v %+v\n%s", err, since, diff)
	}
}

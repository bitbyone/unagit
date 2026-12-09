package gitx

import (
	"fmt"
	"strings"
	"sync"
	"testing"
)

// TestTheLogHearsWhatGitDidNotEveryFile: a command whose output unagit
// reads - a status of many files - is logged as the command alone, and one
// that says a line a file is cut to its first lines and a count.
func TestTheLogHearsWhatGitDidNotEveryFile(t *testing.T) {
	t.Parallel()
	_, clone := repos(t)
	identify(t, clone)
	for i := range 50 {
		write(t, clone, fmt.Sprintf("f%02d.txt", i), "x\n")
	}
	var (
		mu     sync.Mutex
		logged []string
	)
	g := New("", func(l string) { mu.Lock(); logged = append(logged, l); mu.Unlock() })

	out, err := g.Run(clone, "status", "--porcelain", "--untracked-files=all")
	must(t, err)
	if strings.Count(out, "\n") < 50 {
		t.Fatalf("the status lost its files: %q", out)
	}
	if len(logged) != 1 || !strings.HasPrefix(logged[0], "$ git status") {
		t.Fatalf("a status is logged as the command alone: %q", logged)
	}

	logged = nil
	_, err = g.Run(clone, "add", "--verbose", ".")
	must(t, err)
	if len(logged) != 1+loggedLines+1 || logged[len(logged)-1] != fmt.Sprintf("  … %d more lines", 50-loggedLines) {
		t.Fatalf("the output is cut to its first lines and a count: %q", logged)
	}
}

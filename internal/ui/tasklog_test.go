package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// TestATaskLogsAHundredThousandLinesQuickly: a task's log draws each line
// once and keeps the last of them, so a command that says a line a file -
// a pull of a huge repository - does not slow down with every line, and
// what it said last is still on screen.
func TestATaskLogsAHundredThousandLinesQuickly(t *testing.T) {
	t.Parallel()
	a, sc := newTestApp(t)
	release := make(chan struct{})
	start := time.Now()
	onLoop(a, func() bool {
		a.runTask("Pulling a huge repository", func(log func(string)) (string, error) {
			for i := range 100_000 {
				log(fmt.Sprintf("file %06d", i))
			}
			<-release
			return "", nil
		})
		return true
	})
	waitFor(t, a, sc, "file 099999")
	if took := time.Since(start); took > 20*time.Second {
		t.Errorf("logging took %s", took)
	}
	if !strings.Contains(a.screenText(sc), "earlier lines left out") && !strings.Contains(a.screenText(sc), "file 099990") {
		t.Error("the log's last lines are not shown")
	}
	close(release)
	waitGone(t, a, sc, "Pulling a huge repository")
}

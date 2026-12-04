package ui

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/tobola/unagit/internal/agents"
	"github.com/tobola/unagit/internal/forge"
	"github.com/tobola/unagit/internal/mux"
	"github.com/tobola/unagit/internal/muxtest"
	"github.com/tobola/unagit/internal/unibox"
	"github.com/tobola/unagit/internal/unibox/uniboxtest"
)

// fakeUnibox puts a unibox stand-in where this app looks for programs,
// answering with the overview's fixtures and whatever more is given.
func fakeUnibox(t *testing.T, more map[string]uniboxtest.Answer) (*uniboxtest.Fake, func(*App)) {
	t.Helper()
	answers := uniboxtest.Overview()
	for k, v := range more {
		answers[k] = v
	}
	fake := uniboxtest.Install(t, answers)
	return fake, func(a *App) {
		a.findExecutable = func(name string) (string, error) {
			if name == "unibox" {
				return fake.Path, nil
			}
			switch name {
			case "zoxide", "yazi", "herdr", "claude", "codex", "copilot", "opencode", "agy":
				return "", exec.ErrNotFound
			}
			return exec.LookPath(name)
		}
	}
}

// openSandboxes goes to the Sandboxes tab and waits for what unibox said.
func openSandboxes(t *testing.T, a *App, sc tcell.SimulationScreen) {
	t.Helper()
	waitFor(t, a, sc, "acme/gateway")
	typeRunes(sc, "5")
	waitFor(t, a, sc, "billing-5e6f7a8b")
}

// selectSandboxRow puts the focus on the panel of a key - the tasks, the
// cards, the envs - and its cursor on the row.
func selectSandboxRow(t *testing.T, a *App, key string) {
	t.Helper()
	found := onLoop(a, func() bool {
		v := a.sandboxes
		switch key[:2] {
		case "t:":
			for i, r := range v.tasks {
				if r.key() == key {
					v.focus(v.pane.table)
					v.pane.table.Select(i+1, 0)
					return true
				}
			}
		case "s:":
			for i, r := range v.boxes {
				if r.key() == key {
					v.cards.at = i
					v.focus(v.cards)
					return true
				}
			}
		case "e:":
			for i, r := range v.envRows {
				if r.key() == key {
					v.focus(v.envs)
					v.envs.Select(i+1, 0)
					return true
				}
			}
		}
		return false
	})
	if !found {
		t.Fatalf("no row %s", key)
	}
	waitEditorState(t, a, func() bool {
		r, ok := a.sandboxes.chosen()
		return ok && r.key() == key
	})
}

// waitDetail waits for the detail to say something, on screen or below
// what it shows.
func waitDetail(t *testing.T, a *App, text string) {
	t.Helper()
	waitEditorState(t, a, func() bool { return strings.Contains(a.sandboxesPane.detail.GetText(true), text) })
}

// waitCalled waits for the stand-in to have been run with a command line.
func waitCalled(t *testing.T, a *App, fake *uniboxtest.Fake, line string) {
	t.Helper()
	waitEditorState(t, a, func() bool { return fake.Called(line) })
}

// TestTheSandboxesTabShowsItsPanels: the sandboxes as cards with their
// state and tasks, the environment beside them, the tasks of every
// sandbox, the envs and the log; the detail follows the panel with the
// focus and says what unibox says of what it has chosen. The context is
// on the tab itself.
func TestTheSandboxesTabShowsItsPanels(t *testing.T) {
	t.Parallel()
	_, prepare := fakeUnibox(t, nil)
	a, sc, _ := newTestAppSrv(t, prepare)
	waitFor(t, a, sc, "[5]")
	// Wide enough for the detail to stand beside the tasks by itself.
	resizeApp(a, sc, 180, 44)
	openSandboxes(t, a, sc)
	for _, want := range []string{"Sandboxes [B]", "Environment [e]", "Tasks [t]", "Envs [N]", "Log [L]",
		"web · context", "Claude Code, Copi", "running", "2 tasks",
		"rate", "billing-5e6f7a8b", "active", "feat/rate", "billing, gateway", "fix/round",
		"api-box", "1 value missing", "default env web", "2 tokens kept by sbx"} {
		waitFor(t, a, sc, want)
	}
	text := a.screenText(sc)
	if lineOf(text, "Claude Code, Copi") > lineOf(text, "rate") || lineOf(text, "rate") > lineOf(text, "1 value missing") {
		t.Fatalf("not cards, then tasks, then envs:\n%s", text)
	}
	if bar := strings.Split(text, "\n")[0]; !strings.Contains(bar, "Sandboxes [5] "+glyphDot+" web") {
		t.Fatalf("the context is not on the tab: %q", bar)
	}
	// An env's detail is read from unibox: the token sbx lacks, its
	// repositories, the value it asks for that is missing.
	selectSandboxRow(t, a, "e:web")
	waitDetail(t, a, "artifactory")
	waitDetail(t, a, "adrs")
	selectSandboxRow(t, a, "e:api")
	waitDetail(t, a, "jira_user")
	waitDetail(t, a, "not made yet")
	// l moves to the log as it does from every panel.
	typeRunes(sc, "l")
	waitEditorState(t, a, func() bool { return a.tv.GetFocus() == a.sandboxes.log })
	selectSandboxRow(t, a, "s:web")
	waitFor(t, a, sc, "http://127.0.0.1:3000")
	waitDetail(t, a, "jitpack.io")
	waitDetail(t, a, "repo.example.com")
	selectSandboxRow(t, a, "t:gateway-1a2b3c4d")
	waitDetail(t, a, "mounted from /src/gateway")
	selectSandboxRow(t, a, "t:billing-5e6f7a8b")
	waitFor(t, a, sc, "https://gl.test/acme/billing.git")
	typeRunes(sc, "e")
	waitDetail(t, a, "off, not chosen")
	waitDetail(t, a, "anthropic")
	// E is the editors open, here as on every screen.
	typeRunes(sc, "E")
	waitEditorState(t, a, func() bool { return strings.Contains(a.transient, "no running editors") })
	waitEditorState(t, a, func() bool { return a.tv.GetFocus() == a.sandboxes.env })

	// The filter narrows the tasks.
	typeRunes(sc, "t/fix/round")
	waitGone(t, a, sc, "feat/rate")
	waitFor(t, a, sc, "billing-5e6f7a8b")
}

// TestWithoutUniboxTheSandboxesTabSaysSo: the tab is on the bar, grey,
// and going there says in the middle of it that unibox is not there, and
// Enter sets it up; Settings is S, at the bar's right end.
func TestWithoutUniboxTheSandboxesTabSaysSo(t *testing.T) {
	t.Parallel()
	a, sc := newTestApp(t)
	waitFor(t, a, sc, "Sandboxes [5]")
	waitFor(t, a, sc, "Settings [S]")
	bar := strings.Split(a.screenText(sc), "\n")[0]
	if !strings.HasSuffix(strings.TrimRight(bar, " "), "Settings [S]") || strings.Index(bar, "Sandboxes [5]") > strings.Index(bar, "Settings [S]") {
		t.Fatalf("Settings is not at the right end: %q", bar)
	}
	typeRunes(sc, "5")
	waitFor(t, a, sc, "Sandboxes are not available")
	waitFor(t, a, sc, "unibox is not installed")
	text := a.screenText(sc)
	if line := lineOf(text, "Sandboxes are not available"); line < 6 {
		t.Fatalf("the word is not in the middle of the tab, at line %d:\n%s", line, text)
	}
	// Enter sets unibox up, from installing it.
	sc.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	waitFor(t, a, sc, "Set up Unibox")
	waitFor(t, a, sc, "Install Unibox")
	sc.InjectKey(tcell.KeyEsc, 0, tcell.ModNone)
	waitGone(t, a, sc, "Install Unibox")
	typeRunes(sc, "1")
	waitEditorState(t, a, func() bool { return a.currentTab() == pageProjects })
	typeRunes(sc, "S")
	waitEditorState(t, a, func() bool { return a.currentTab() == pageSettings })
}

// TestATaskResumesInAZellijSplit: o asks where, the places of the
// multiplexer among them, and runs unibox resume there, written down with
// its sandbox and task so Activity lists the agent.
func TestATaskResumesInAZellijSplit(t *testing.T) {
	t.Parallel()
	tool, prepareMux := fakeMux(t)
	fake, prepare := fakeUnibox(t, nil)
	a, sc, _ := newTestAppSrv(t, prepareMux, prepare)
	openSandboxes(t, a, sc)
	selectSandboxRow(t, a, "t:gateway-1a2b3c4d")
	typeRunes(sc, "r")
	waitFor(t, a, sc, "Resume rate with Claude Code · where")
	for _, want := range []string{"This Terminal", "Zellij Tab", "Zellij Split Right"} {
		waitFor(t, a, sc, want)
	}
	pickPlace(t, a, sc, "claude", "Zellij Split Right")
	waitEditorState(t, a, func() bool { return strings.Contains(a.transient, "opened Claude Code in Zellij: web/rate") })
	var split []string
	for _, call := range tool.Calls(t) {
		if slices.Contains(call.Args, "new-pane") {
			split = call.Args
		}
	}
	if !slices.Contains(split, fake.Path) || strings.Join(split[len(split)-2:], " ") != "resume gateway-1a2b3c4d" {
		t.Fatalf("split: %v", split)
	}
	rows := a.sessions.List()
	if len(rows) != 1 || rows[0].Editor != "claude" || rows[0].Sandbox != "web" || rows[0].Task != "gateway-1a2b3c4d" {
		t.Fatalf("recorded: %+v", rows)
	}
}

// pickPlace chooses a place in the picker that asks where an agent goes.
func pickPlace(t *testing.T, a *App, sc tcell.SimulationScreen, agent, place string) {
	t.Helper()
	ag, _ := agents.ByID(agent)
	items := onLoop(a, func() []pickItem { return a.orderPlaces(placeOfAgent, a.agentPlaces(ag)) })
	at := -1
	for i, it := range items {
		if it.Label == place {
			at = i
		}
	}
	if at < 0 {
		t.Fatalf("%q not offered: %v", place, items)
	}
	waitFor(t, a, sc, "NORMAL")
	typeRunes(sc, strings.Repeat("k", len(items)))
	if at > 0 {
		typeRunes(sc, strings.Repeat("j", at))
	}
	sc.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
}

// TestATaskResumesWithAnotherAgentHere: a picks among the sandbox's
// agents, and in this terminal unibox resume has it until it ends.
func TestATaskResumesWithAnotherAgentHere(t *testing.T) {
	t.Parallel()
	fake, prepare := fakeUnibox(t, nil)
	a, sc, _ := newTestAppSrv(t, prepare)
	openSandboxes(t, a, sc)
	selectSandboxRow(t, a, "t:billing-5e6f7a8b")
	typeRunes(sc, "a")
	waitFor(t, a, sc, "Resume billing-5e6f7a8b with")
	waitFor(t, a, sc, "Copilot CLI")
	waitFor(t, a, sc, "NORMAL")
	typeRunes(sc, "kk")
	sc.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	waitFor(t, a, sc, "Resume billing-5e6f7a8b with Claude Code · where")
	pickPlace(t, a, sc, "claude", "This Terminal")
	waitCalled(t, a, fake, "resume billing-5e6f7a8b --agent claude")
	waitEditorState(t, a, func() bool { return strings.Contains(a.transient, "Claude Code ended in web/billing-5e6f7a8b") })
}

// TestASandboxIsStoppedAndARefusalIsAWarning: x stops the sandbox with
// unibox and says what unibox said; d asks, and unibox refusing to lose
// work not pushed is a warning naming what to do.
func TestASandboxIsStoppedAndARefusalIsAWarning(t *testing.T) {
	t.Parallel()
	fake, prepare := fakeUnibox(t, map[string]uniboxtest.Answer{
		"sandbox stop web --json":     uniboxtest.OK("stopped web"),
		"sandbox rm web --yes --json": uniboxtest.Failure("unpushed_work", "task rate has commits not pushed - push them first", 4),
	})
	a, sc, _ := newTestAppSrv(t, prepare)
	openSandboxes(t, a, sc)
	selectSandboxRow(t, a, "s:web")
	typeRunes(sc, "x")
	waitCalled(t, a, fake, "sandbox stop web --json")
	waitEditorState(t, a, func() bool { return strings.Contains(a.transient, "stopped web") })

	selectSandboxRow(t, a, "s:web")
	typeRunes(sc, "d")
	waitFor(t, a, sc, "Remove sandbox web")
	waitFor(t, a, sc, "its tasks go with it")
	keys := buttonKeys([]string{"Cancel", "Remove", "Force Remove"})
	typeRunes(sc, string(keys[1]))
	waitCalled(t, a, fake, "sandbox rm web --yes --json")
	waitFor(t, a, sc, "push them first")
	// The log has both, and how each went.
	sc.InjectKey(tcell.KeyEsc, 0, tcell.ModNone)
	waitGone(t, a, sc, "push them first")
	waitFor(t, a, sc, "Stopping web")
	waitFor(t, a, sc, "Removing web")
	got := onLoop(a, func() []string {
		var levels []string
		for _, e := range a.ubxLog {
			levels = append(levels, e.title+": "+e.level)
		}
		return levels
	})
	if !slices.Equal(got, []string{"Stopping web: done", "Removing web: refused"}) {
		t.Fatalf("log: %v", got)
	}
}

// TestAnEnvsTokensAreStoredInTheTerminal: K on an env lists the tokens its
// sandboxes use and whether sbx has each; Enter has unibox ask for one in
// this terminal, d has sbx forget one after asking.
func TestAnEnvsTokensAreStoredInTheTerminal(t *testing.T) {
	t.Parallel()
	fake, prepare := fakeUnibox(t, map[string]uniboxtest.Answer{
		"secret rm anthropic -e web --scope global --json": uniboxtest.OK("removed anthropic"),
	})
	a, sc, _ := newTestAppSrv(t, prepare)
	openSandboxes(t, a, sc)
	selectSandboxRow(t, a, "e:web")
	typeRunes(sc, "K")
	waitFor(t, a, sc, "Tokens of web")
	waitFor(t, a, sc, "artifactory")
	waitFor(t, a, sc, "missing")
	waitFor(t, a, sc, "NORMAL")
	typeRunes(sc, "j")
	sc.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	waitCalled(t, a, fake, "secret set artifactory -e web")
	waitEditorState(t, a, func() bool { return strings.Contains(a.transient, "storing the token of artifactory - done") })

	selectSandboxRow(t, a, "e:web")
	typeRunes(sc, "K")
	waitFor(t, a, sc, "Tokens of web")
	waitFor(t, a, sc, "NORMAL")
	typeRunes(sc, "k")
	typeRunes(sc, "d")
	waitFor(t, a, sc, "anthropic?")
	typeRunes(sc, string(buttonKeys([]string{"Cancel", "Remove"})[1]))
	waitCalled(t, a, fake, "secret rm anthropic -e web --scope global --json")
}

// TestAMissingValueIsSetForTheEnv: V on an env lists what it asks of you;
// Enter on a missing one sets it, for that env unless chosen otherwise.
func TestAMissingValueIsSetForTheEnv(t *testing.T) {
	t.Parallel()
	fake, prepare := fakeUnibox(t, nil)
	a, sc, _ := newTestAppSrv(t, prepare)
	resizeApp(a, sc, 140, 40)
	openSandboxes(t, a, sc)
	selectSandboxRow(t, a, "e:api")
	typeRunes(sc, "V")
	waitFor(t, a, sc, "Values of api")
	for _, want := range []string{"jira_user", "missing", "your Jira login"} {
		waitFor(t, a, sc, want)
	}
	waitFor(t, a, sc, "NORMAL")
	sc.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	waitFor(t, a, sc, "Set jira_user")
	setField(t, a, frontForm(a), 0, "dev")
	pressButton(t, a, sc, frontForm(a), "Set")
	waitCalled(t, a, fake, "var set jira_user dev -e api --json")
}

// TestUniboxSettingsSetOnlyWhatChanged: U is unibox's configuration as a
// form, and saving it sets what was changed and nothing else.
func TestUniboxSettingsSetOnlyWhatChanged(t *testing.T) {
	t.Parallel()
	fake, prepare := fakeUnibox(t, nil)
	a, sc, _ := newTestAppSrv(t, prepare)
	openSandboxes(t, a, sc)
	typeRunes(sc, "U")
	waitFor(t, a, sc, "Unibox settings")
	waitFor(t, a, sc, "Default env")
	waitFor(t, a, sc, "Stop a sandbox when idle")
	form := frontForm(a)
	onLoop(a, func() bool {
		form.GetFormItemByLabel("Stop a sandbox when idle").(*tview.Checkbox).SetChecked(true)
		return true
	})
	pressButton(t, a, sc, form, "Save")
	waitCalled(t, a, fake, "config set stop_idle true --json")
	for _, call := range fake.Calls() {
		if strings.HasPrefix(call, "config set") && call != "config set stop_idle true --json" {
			t.Fatalf("set what did not change: %v", fake.Calls())
		}
	}
}

// TestANewTaskIsCheckedThenRun: n on a sandbox lists what a task can be
// given - the env's index, its always one marked, and the user's clones -
// several marked at once; the form names the task and picks the agent;
// unibox is asked what stands in the way, the push it names is offered,
// and unibox run gets exactly what was chosen.
func TestANewTaskIsCheckedThenRun(t *testing.T) {
	t.Parallel()
	fake, prepare := fakeUnibox(t, map[string]uniboxtest.Answer{
		"task check * --json": uniboxtest.JSON(`{"api_version":2,"ready":false,"needs":[{"code":"branch_not_pushed","message":"the forge has no branch main - push it first","repository":"gateway"},{"code":"env_changed","message":"env web changed since sandbox web was created","warning":true}],"repositories":[]}`),
	})
	a, sc, _ := newTestAppSrv(t, prepare)
	resizeApp(a, sc, 120, 34)
	waitFor(t, a, sc, "acme/gateway")
	p := newRealProject(t, a, "acme/gateway")
	changeOnLoop(a, a.refreshDisk)
	openSandboxes(t, a, sc)
	selectSandboxRow(t, a, "s:web")
	typeRunes(sc, "n")
	waitFor(t, a, sc, "New task in web · what to work on")
	waitFor(t, a, sc, "index · always")
	waitFor(t, a, sc, "1 marked")
	waitFor(t, a, sc, "NORMAL")
	waitFor(t, a, sc, "acme/gateway")
	typeRunes(sc, "j ")
	waitFor(t, a, sc, "2 marked")
	sc.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	waitFor(t, a, sc, "New task in web · adrs, acme/gateway")
	waitFor(t, a, sc, "Esc stop typing")
	typeRunes(sc, "rate-fix")
	sc.InjectKey(tcell.KeyEsc, 0, tcell.ModNone)
	waitFor(t, a, sc, "NORMAL")
	typeRunes(sc, string(buttonKeys([]string{"Start", "Repositories", "Cancel"})[0]))
	waitFor(t, a, sc, "rate-fix with Claude Code · where")
	pickPlace(t, a, sc, "claude", "This Terminal")
	waitFor(t, a, sc, "push it first")
	waitFor(t, a, sc, "env web changed")
	// unibox run refuses a branch the forge lacks: no start without the push.
	if strings.Contains(a.screenText(sc), "Start Anyway") {
		t.Fatal("a start unibox would refuse is offered")
	}
	keys := buttonKeys([]string{"Cancel", "Push and Start"})
	typeRunes(sc, string(keys[1]))
	run := "run --repo adrs --repo " + p.clone + " --task rate-fix --only -s web --push --agent claude"
	waitCalled(t, a, fake, run)
	if !fake.Called("task check --repo adrs --repo " + p.clone + " --task rate-fix --only -s web --json") {
		t.Fatalf("not checked first: %v", fake.Calls())
	}
}

// TestTheNewTaskFormFitsItsFrame: the form of a new task keeps its fields
// inside its frame at every size, legible.
func TestTheNewTaskFormFitsItsFrame(t *testing.T) {
	t.Parallel()
	for _, size := range []struct{ w, h int }{{120, 34}, {100, 30}, {80, 24}} {
		t.Run(fmt.Sprintf("%dx%d", size.w, size.h), func(t *testing.T) {
			_, prepare := fakeUnibox(t, nil)
			a, sc, _ := newTestAppSrv(t, prepare)
			resizeApp(a, sc, size.w, size.h)
			openSandboxes(t, a, sc)
			selectSandboxRow(t, a, "s:web")
			typeRunes(sc, "n")
			waitFor(t, a, sc, "New task in web · what to work on")
			assertLegible(t, a, sc, "what a new task works on")
			waitFor(t, a, sc, "NORMAL")
			sc.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
			waitFor(t, a, sc, "New task in web · adrs")
			assertFormFits(t, a, sc, frontForm(a), "Name", "Branch", "Checkouts", "Push the branch", "Agent", "Start", "Repositories", "Cancel")
			assertLegible(t, a, sc, "the form of a new task")
		})
	}
}

// TestANewTaskStartsFromAnyScreen: Ctrl-S on the repositories opens the
// new task in the context's sandbox with the repository under the cursor
// marked beside the index's own.
func TestANewTaskStartsFromAnyScreen(t *testing.T) {
	t.Parallel()
	_, prepare := fakeUnibox(t, nil)
	a, sc, _ := newTestAppSrv(t, prepare)
	resizeApp(a, sc, 120, 34)
	waitFor(t, a, sc, "acme/gateway")
	newRealProject(t, a, "acme/gateway")
	changeOnLoop(a, a.refreshDisk)
	changeOnLoop(a, func() {
		a.projectsPane.selectWhere(func(i int) bool { return a.projects[i].PathWithNamespace == "acme/gateway" })
	})
	pickAction(t, a, sc, ":", "New Sandbox Task…")
	waitFor(t, a, sc, "what to work on")
	waitFor(t, a, sc, "2 marked")
}

// TestTheSandboxesTabFitsEverySize: the panels and the detail stay inside
// their frames, every heading on screen, legible in the default theme.
func TestTheSandboxesTabFitsEverySize(t *testing.T) {
	t.Parallel()
	_, prepare := fakeUnibox(t, nil)
	a, sc, _ := newTestAppSrv(t, prepare)
	openSandboxes(t, a, sc)
	selectSandboxRow(t, a, "t:gateway-1a2b3c4d")
	for _, size := range [][2]int{{80, 24}, {120, 34}, {200, 50}} {
		resizeApp(a, sc, size[0], size[1])
		waitFor(t, a, sc, "TASK")
		waitFor(t, a, sc, "rate")
		waitFor(t, a, sc, "web")
		text := a.screenText(sc)
		for _, line := range strings.Split(text, "\n") {
			if cells(line) > size[0] {
				t.Fatalf("%dx%d: a line wider than the terminal: %q", size[0], size[1], line)
			}
		}
		assertLegible(t, a, sc, "sandboxes")
	}
}

// TestTheSandboxFormsFitTheirFrames: unibox's settings and a new value, at
// several sizes - every field and button inside the frame, its border whole
// on every row, every label on screen, legible.
func TestTheSandboxFormsFitTheirFrames(t *testing.T) {
	t.Parallel()
	for _, size := range []struct{ w, h int }{{120, 34}, {100, 30}, {80, 24}} {
		t.Run(fmt.Sprintf("%dx%d", size.w, size.h), func(t *testing.T) {
			_, prepare := fakeUnibox(t, nil)
			a, sc, _ := newTestAppSrv(t, prepare)
			resizeApp(a, sc, size.w, size.h)
			openSandboxes(t, a, sc)
			typeRunes(sc, "U")
			waitFor(t, a, sc, "Unibox settings")
			assertFormFits(t, a, sc, frontForm(a), "Default env", "Stop a sandbox when idle", "Paste images from the clipboard", "Save", "Cancel")
			assertLegible(t, a, sc, "Unibox settings")
			// Esc is the form's only once it has the keys: before, it
			// went to the screen beneath and the form stayed.
			form := frontForm(a)
			eventually(t, a, "the form with the keys", form.HasFocus)
			sc.InjectKey(tcell.KeyEsc, 0, tcell.ModNone)
			waitGone(t, a, sc, "Unibox settings")

			selectSandboxRow(t, a, "e:api")
			typeRunes(sc, "V")
			waitFor(t, a, sc, "jira_user")
			assertLegible(t, a, sc, "your values")
			waitFor(t, a, sc, "NORMAL")
			typeRunes(sc, "a")
			waitFor(t, a, sc, "New value")
			assertFormFits(t, a, sc, frontForm(a), "Name", "Value", "For", "this env", "Set", "Cancel")
			sc.InjectKey(tcell.KeyEsc, 0, tcell.ModNone)
			sc.InjectKey(tcell.KeyEsc, 0, tcell.ModNone)
			waitGone(t, a, sc, "New value")

			selectSandboxRow(t, a, "s:web")
			typeRunes(sc, "M")
			waitFor(t, a, sc, "Resources of web")
			assertFormFits(t, a, sc, frontForm(a), "CPUs", "Memory", "Set", "Cancel")
			assertLegible(t, a, sc, "the resources")
			assertLegible(t, a, sc, "a new value")
		})
	}
}

// assertFormFits checks a form in its frame: its fields and buttons inside
// it, its right border on every row - a field too wide is drawn over it,
// whatever rectangle tview gave the field - and each of wants on screen.
func assertFormFits(t *testing.T, a *App, sc tcell.SimulationScreen, form *tview.Form, wants ...string) {
	t.Helper()
	type measured struct {
		inner, frame rect
		items        map[string]rect
	}
	m := onLoop(a, func() measured {
		var out measured
		x, y, w, h := form.GetInnerRect()
		out.inner = rect{x, y, w, h}
		x, y, w, h = form.GetRect()
		out.frame = rect{x, y, w, h}
		out.items = map[string]rect{}
		for i := 0; i < form.GetFormItemCount(); i++ {
			item := form.GetFormItem(i)
			x, y, w, h := item.GetRect()
			out.items[item.GetLabel()] = rect{x, y, w, h}
		}
		for i := 0; i < form.GetButtonCount(); i++ {
			b := form.GetButton(i)
			x, y, w, h := b.GetRect()
			out.items["button "+b.GetLabel()] = rect{x, y, w, h}
		}
		return out
	})
	text := a.screenText(sc)
	for label, r := range m.items {
		if !r.within(m.inner) {
			t.Errorf("%q is drawn at %v, outside the frame %v\n%s", label, r, m.inner, text)
		}
	}
	for y := m.frame.y + 1; y < m.frame.y+m.frame.h-1; y++ {
		if r, _ := cellAt(a, sc, m.frame.x+m.frame.w-1, y); r != '│' {
			t.Errorf("row %d: the frame's right border is missing (%q):\n%s", y, r, text)
			break
		}
	}
	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Errorf("%q is not on screen:\n%s", want, text)
		}
	}
}

// TestASandboxWithAnAgentAsksTheSandboxMostUsedFirst: Sandbox with
// Claude Code… on a repository asks which sandbox only when more than one
// runs it; Sandbox with Codex… does, the context's first, then the most
// used, an env's sandbox not made yet among them - and runs the agent
// there, the clone mounted.
func TestASandboxWithAnAgentAsksTheSandboxMostUsedFirst(t *testing.T) {
	t.Parallel()
	answers := map[string]uniboxtest.Answer{
		"task check * --json": uniboxtest.JSON(`{"api_version":2,"ready":true,"needs":[],"repositories":[]}`),
	}
	fake, prepare := fakeUnibox(t, answers)
	a, sc, _ := newTestAppSrv(t, prepare)
	waitFor(t, a, sc, "acme/gateway")
	p := newRealProject(t, a, "acme/gateway")
	changeOnLoop(a, a.refreshDisk)
	// Only web runs Claude Code: no question of which sandbox.
	pickMuxAction(t, a, sc, "Sandbox with Claude Code…")
	waitFor(t, a, sc, "acme/gateway with Claude Code in web · where")
	pickPlace(t, a, sc, "claude", "This Terminal")
	waitCalled(t, a, fake, "run --repo "+p.clone+" -s web --agent claude")

	// Codex is api's, whose sandbox is made on the way.
	pickMuxAction(t, a, sc, "Sandbox with Codex…")
	waitFor(t, a, sc, "acme/gateway with Codex in api-box · where")
	pickPlace(t, a, sc, "codex", "This Terminal")
	waitCalled(t, a, fake, "run --repo "+p.clone+" -s api-box -e api --agent codex")
}

// TestTheContextsSandboxIsOfferedWithoutAsking: the context's sandbox has
// actions of its own, which ask only where; a worktree goes in cloned.
func TestTheContextsSandboxIsOfferedWithoutAsking(t *testing.T) {
	t.Parallel()
	fake, prepare := fakeUnibox(t, map[string]uniboxtest.Answer{
		"task check * --json": uniboxtest.JSON(`{"api_version":2,"ready":true,"needs":[],"repositories":[]}`),
	})
	a, sc, _ := newTestAppSrv(t, prepare)
	gateway, billing := t.TempDir(), t.TempDir()
	waitFor(t, a, sc, "acme/gateway")
	openSandboxes(t, a, sc)
	acts := onLoop(a, func() []string {
		var names []string
		for _, act := range a.openInSandboxActions(func() sandboxTarget {
			return sandboxTarget{label: "feat", dirs: []string{gateway, billing}, clone: true}
		}, nil) {
			names = append(names, act.name)
		}
		return names
	})
	for _, want := range []string{"Open in Sandbox…", "Sandbox with Claude Code…", "Sandbox with Claude Code in web…", "Sandbox with Copilot CLI in web…", "Sandbox with Codex…"} {
		if !slices.Contains(acts, want) {
			t.Fatalf("%q is not offered: %v", want, acts)
		}
	}
	if slices.Contains(acts, "Sandbox with Codex in web…") {
		t.Fatalf("an agent the context's sandbox lacks is offered in it: %v", acts)
	}
	changeOnLoop(a, func() {
		for _, act := range a.openInSandboxActions(func() sandboxTarget {
			return sandboxTarget{label: "feat", dirs: []string{gateway, billing}, clone: true}
		}, nil) {
			if act.name == "Sandbox with Copilot CLI in web…" {
				act.run()
			}
		}
	})
	waitFor(t, a, sc, "feat with Copilot CLI in web · where")
	pickPlace(t, a, sc, "copilot", "This Terminal")
	waitCalled(t, a, fake, "run --repo "+gateway+" --repo "+billing+" -s web --clone --agent copilot")
}

// TestMarkedRepositoriesGoIntoOneSandbox: the marked repositories offer
// the sandbox's actions as one row does, and go into one task together -
// mounted while every one is cloned, else all cloned in the sandbox.
func TestMarkedRepositoriesGoIntoOneSandbox(t *testing.T) {
	t.Parallel()
	fake, prepare := fakeUnibox(t, map[string]uniboxtest.Answer{
		"task check * --json": uniboxtest.JSON(`{"api_version":2,"ready":true,"needs":[],"repositories":[]}`),
	})
	a, sc, _ := newTestAppSrv(t, prepare)
	waitFor(t, a, sc, "acme/gateway")
	gw := newRealProject(t, a, "acme/gateway")
	bl := newRealProject(t, a, "acme/billing")
	changeOnLoop(a, a.refreshDisk)
	openSandboxes(t, a, sc)
	picked := onLoop(a, func() []forge.Project {
		var out []forge.Project
		for _, path := range []string{"acme/gateway", "acme/billing"} {
			out = append(out, a.projByKey[projectKey{a.cfg.Instances[0].ID, path}])
		}
		return out
	})
	run := func(projects []forge.Project, name string) {
		t.Helper()
		ran := onLoop(a, func() bool {
			for _, act := range a.markedRepositoryActions(a.projectsPane, projects) {
				if act.name == name && act.when() {
					act.run()
					return true
				}
			}
			return false
		})
		if !ran {
			t.Fatalf("%q is not offered for the marked repositories", name)
		}
	}
	run(picked, "Sandbox with Claude Code in web…")
	waitFor(t, a, sc, "2 repositories with Claude Code in web · where")
	pickPlace(t, a, sc, "claude", "This Terminal")
	waitCalled(t, a, fake, "run --repo "+gw.clone+" --repo "+bl.clone+" -s web --agent claude")

	// One not on disk sends them all in cloned.
	tool := forge.Project{Instance: picked[0].Instance, PathWithNamespace: "acme/tool"}
	url := onLoop(a, func() string { return a.httpsAddress(tool) })
	run(append(picked, tool), "Sandbox with Claude Code in web…")
	waitFor(t, a, sc, "3 repositories with Claude Code in web · where")
	pickPlace(t, a, sc, "claude", "This Terminal")
	gwURL := onLoop(a, func() string { return a.httpsAddress(picked[0]) })
	blURL := onLoop(a, func() string { return a.httpsAddress(picked[1]) })
	waitCalled(t, a, fake, "run --repo "+gwURL+" --repo "+blURL+" --repo "+url+" -s web --clone --agent claude")
}

// TestAMergeRequestGoesIntoASandboxCloned: Sandbox with… on a merge
// request clones its repository in the sandbox on its source branch,
// whatever is on disk.
func TestAMergeRequestGoesIntoASandboxCloned(t *testing.T) {
	t.Parallel()
	fake, prepare := fakeUnibox(t, map[string]uniboxtest.Answer{
		"task check * --json": uniboxtest.JSON(`{"api_version":2,"ready":true,"needs":[],"repositories":[]}`),
	})
	a, sc, _ := newTestAppSrv(t, prepare)
	waitFor(t, a, sc, "acme/gateway")
	openSandboxes(t, a, sc)
	mr := onLoop(a, func() forge.MergeRequest { return a.mrs[0] })
	url := onLoop(a, func() string { return a.mergeRequestTarget(mr).dirs[0] })
	if url == "" || mr.SourceBranch == "" {
		t.Fatalf("the fixture's merge request has no address or branch: %q %+v", url, mr)
	}
	changeOnLoop(a, func() {
		for _, act := range a.mergeRequestActions(a.mrsPane, mr) {
			if act.name == "Sandbox with Claude Code in web…" {
				act.run()
			}
		}
	})
	waitFor(t, a, sc, "with Claude Code in web · where")
	pickPlace(t, a, sc, "claude", "This Terminal")
	waitCalled(t, a, fake, "run --branch "+mr.SourceBranch+" --repo "+url+" -s web --clone --agent claude")
}

// TestAnEnvsPortsAreAddedAndForgotten: p on an env lists its ports, the
// team's and yours, whether a sandbox is made or not; a names one of
// yours, d forgets one after asking, and a team's cannot be.
func TestAnEnvsPortsAreAddedAndForgotten(t *testing.T) {
	t.Parallel()
	fake, prepare := fakeUnibox(t, map[string]uniboxtest.Answer{
		"port add api 8080 -e web --json": uniboxtest.OK("added api"),
		"port rm devtools -e web --json":  uniboxtest.OK("forgot devtools"),
	})
	a, sc, _ := newTestAppSrv(t, prepare)
	openSandboxes(t, a, sc)
	selectSandboxRow(t, a, "e:web")
	typeRunes(sc, "p")
	waitFor(t, a, sc, "Ports of web")
	for _, want := range []string{"devtools", "9333:9222", "fe", "on at start", "team"} {
		waitFor(t, a, sc, want)
	}
	waitFor(t, a, sc, "NORMAL")
	typeRunes(sc, "a")
	waitFor(t, a, sc, "New port · web")
	assertLegible(t, a, sc, "New port · web")
	setField(t, a, frontForm(a), 0, "api")
	setField(t, a, frontForm(a), 1, "8080")
	pressButton(t, a, sc, frontForm(a), "Add")
	waitCalled(t, a, fake, "port add api 8080 -e web --json")

	selectSandboxRow(t, a, "e:web")
	typeRunes(sc, "p")
	waitFor(t, a, sc, "Ports of web")
	waitFor(t, a, sc, "NORMAL")
	typeRunes(sc, "d")
	waitFor(t, a, sc, "Forget your port devtools, named for")
	typeRunes(sc, string(buttonKeys([]string{"Cancel", "Forget"})[1]))
	waitCalled(t, a, fake, "port rm devtools -e web --json")
}

// TestYourConfigurationListsWhatYouSaid: Y lists everything the person
// said to unibox, a tab for each kind of thing - Tab or a tab's number
// goes to another - and d forgets one where it was said, after which the
// list opens again on the same tab.
func TestYourConfigurationListsWhatYouSaid(t *testing.T) {
	t.Parallel()
	fake, prepare := fakeUnibox(t, map[string]uniboxtest.Answer{
		"repo rm notes -e web -g --json": uniboxtest.OK("forgot notes"),
	})
	a, sc, _ := newTestAppSrv(t, prepare)
	resizeApp(a, sc, 140, 40)
	openSandboxes(t, a, sc)
	typeRunes(sc, "Y")
	waitFor(t, a, sc, "Your Unibox configuration")
	for _, want := range []string{"Settings 3", "Values 0", "Ports 1", "Repositories 1", "Tokens 2", "Network 0", "default env", "stop a sandbox when idle"} {
		waitFor(t, a, sc, want)
	}
	assertLegible(t, a, sc, "Your Unibox configuration")
	waitFor(t, a, sc, "NORMAL")
	sc.InjectKey(tcell.KeyTab, 0, tcell.ModNone)
	waitFor(t, a, sc, "No value of yours")
	typeRunes(sc, "3")
	waitFor(t, a, sc, "AT START")
	waitFor(t, a, sc, "9333:9222")
	typeRunes(sc, "5")
	waitFor(t, a, sc, "USED BY")
	waitFor(t, a, sc, "anthropic")
	typeRunes(sc, "4")
	waitFor(t, a, sc, "~/notes")
	waitFor(t, a, sc, "NORMAL")
	typeRunes(sc, "d")
	waitFor(t, a, sc, "Forget notes, named for every env?")
	typeRunes(sc, string(buttonKeys([]string{"Cancel", "Forget"})[1]))
	waitCalled(t, a, fake, "repo rm notes -e web -g --json")
	waitFor(t, a, sc, "Your Unibox configuration")
	waitFor(t, a, sc, "ADDRESS")
}

// TestMarkedRepositoriesGoIntoTheIndexTogether: Add to Unibox Index… on
// marked repositories asks once which index and when, then names each.
func TestMarkedRepositoriesGoIntoTheIndexTogether(t *testing.T) {
	t.Parallel()
	fake, prepare := fakeUnibox(t, map[string]uniboxtest.Answer{
		"repo add * --json": uniboxtest.OK("named"),
	})
	a, sc, _ := newTestAppSrv(t, prepare)
	openSandboxes(t, a, sc)
	sources := onLoop(a, func() []string {
		var out []string
		for _, pr := range a.projects[:2] {
			out = append(out, a.indexSource(pr))
		}
		return out
	})
	changeOnLoop(a, func() { a.markedIndexAction(a.projectsPane, a.projects[:2]).run() })
	waitFor(t, a, sc, "2 repositories · into which index")
	waitFor(t, a, sc, "NORMAL")
	sc.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	waitFor(t, a, sc, "2 repositories · when a task takes it")
	waitFor(t, a, sc, "NORMAL")
	sc.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	for _, source := range sources {
		waitCalled(t, a, fake, "repo add "+source+" --default always -g --json")
	}
	waitEditorState(t, a, func() bool { return strings.Contains(a.transient, "2 done") })
}

// TestTheSandboxesAreReadAgainWhenTheTerminalComesBack: unibox may have
// changed in another window, so focus regained reads it again once what
// is shown is not fresh.
func TestTheSandboxesAreReadAgainWhenTheTerminalComesBack(t *testing.T) {
	t.Parallel()
	fake, prepare := fakeUnibox(t, nil)
	a, sc, _ := newTestAppSrv(t, prepare)
	openSandboxes(t, a, sc)
	reads := func() int {
		n := 0
		for _, c := range fake.Calls() {
			if c == "sandbox ls --json" {
				n++
			}
		}
		return n
	}
	waitEditorState(t, a, func() bool { return !a.ubx.loading })
	before := reads()
	changeOnLoop(a, func() { a.ubx.at = a.ubx.at.Add(-time.Minute) })
	must(t, sc.PostEvent(tcell.NewEventFocus(true)))
	waitEditorState(t, a, func() bool { return reads() > before })
}

// TestASandboxsPortsSayOnInTheirColour: p on a sandbox lays its ports out
// as a table, and a port on now is in the colour of what runs while one
// off is not - the two once read alike.
func TestASandboxsPortsSayOnInTheirColour(t *testing.T) {
	t.Parallel()
	_, prepare := fakeUnibox(t, nil)
	a, sc, _ := newTestAppSrv(t, prepare)
	resizeApp(a, sc, 120, 34)
	openSandboxes(t, a, sc)
	selectSandboxRow(t, a, "s:web")
	typeRunes(sc, "p")
	waitFor(t, a, sc, "Ports of web")
	waitFor(t, a, sc, "MAPPING")
	waitFor(t, a, sc, "devtools")
	ink := func(name string) tcell.Color {
		return onLoop(a, func() tcell.Color {
			cells, w, h := sc.GetContents()
			for y := 0; y < h; y++ {
				var b strings.Builder
				for x := 0; x < w; x++ {
					if r := cells[y*w+x].Runes; len(r) > 0 {
						b.WriteRune(r[0])
					} else {
						b.WriteRune(' ')
					}
				}
				line := []rune(b.String())
				at := strings.Index(string(line), name+" ")
				if at < 0 {
					continue
				}
				// The NOW column follows the mapping: the first on or off after it.
				rest := string(line)[at:]
				for _, word := range []string{" on ", " off "} {
					if i := strings.Index(rest, word); i >= 0 {
						x := len([]rune(string(line)[:at+i+1]))
						fg, _, _ := cells[y*w+x].Style.Decompose()
						return fg
					}
				}
			}
			return tcell.ColorDefault
		})
	}
	on, off := ink("fe"), ink("devtools")
	if on == off {
		t.Fatalf("on and off ports are both drawn in %v", on)
	}
	if want := onLoop(a, func() tcell.Color { return role("sandboxes.running") }); on.Hex() != want.Hex() {
		t.Fatalf("an on port is %v, want the running colour %v", on, want)
	}
}

// TestAKeptTokenIsStoredAgainFromYourConfiguration: Enter on the overview's
// Tokens tab has unibox ask for the token again in this terminal, rather
// than opening the env's list of tokens with the same row in it.
func TestAKeptTokenIsStoredAgainFromYourConfiguration(t *testing.T) {
	t.Parallel()
	fake, prepare := fakeUnibox(t, nil)
	a, sc, _ := newTestAppSrv(t, prepare)
	resizeApp(a, sc, 140, 40)
	openSandboxes(t, a, sc)
	typeRunes(sc, "Y")
	waitFor(t, a, sc, "Your Unibox configuration")
	waitFor(t, a, sc, "NORMAL")
	typeRunes(sc, "5")
	waitFor(t, a, sc, "USED BY")
	waitFor(t, a, sc, "store again")
	sc.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	waitCalled(t, a, fake, "secret set anthropic -e web")
	waitFor(t, a, sc, "Your Unibox configuration")
	waitFor(t, a, sc, "USED BY")
}

// TestNoTokenMissingOffersNothingToStore: with every token stored, a in
// an env's tokens is not offered, and pressed says so instead of handing
// the terminal to unibox only to have it say the same and return.
func TestNoTokenMissingOffersNothingToStore(t *testing.T) {
	t.Parallel()
	fake, prepare := fakeUnibox(t, nil)
	a, sc, _ := newTestAppSrv(t, prepare)
	openSandboxes(t, a, sc)
	changeOnLoop(a, func() { a.showSecrets(*a.ubx.overview.Env("api")) })
	waitFor(t, a, sc, "Tokens of api")
	waitFor(t, a, sc, "NORMAL")
	if text := a.screenText(sc); strings.Contains(text, "store missing") {
		t.Fatalf("a is offered with nothing missing:\n%s", text)
	}
	typeRunes(sc, "a")
	waitEditorState(t, a, func() bool { return strings.Contains(a.transient, "sbx has every token api needs") })
	if slices.Contains(fake.Calls(), "secret set -e api") {
		t.Fatal("unibox was run with nothing to store")
	}
}

// TestOnlyTheFocusedPanelHasABand: with the keys on the envs, the tasks'
// list draws no selection band - two bands left it unclear which list j
// and k move - and it has it again once the focus comes back.
func TestOnlyTheFocusedPanelHasABand(t *testing.T) {
	t.Parallel()
	_, prepare := fakeUnibox(t, nil)
	a, sc, _ := newTestAppSrv(t, prepare)
	resizeApp(a, sc, 140, 40)
	openSandboxes(t, a, sc)
	waitFor(t, a, sc, "billing-5e6f7a8b")
	_, band, _ := styleSelected.Decompose()
	// banded is whether the row naming text is drawn on the selection band.
	banded := func(text string) bool {
		return onLoop(a, func() bool {
			cells, w, h := sc.GetContents()
			for y := 0; y < h; y++ {
				var b strings.Builder
				for x := 0; x < w; x++ {
					if r := cells[y*w+x].Runes; len(r) > 0 {
						b.WriteRune(r[0])
					} else {
						b.WriteRune(' ')
					}
				}
				// The list is the left of the screen; the detail's title
				// names the task too.
				if at := strings.Index(b.String(), text); at >= 0 && len([]rune(b.String()[:at])) < w/2 {
					x := len([]rune(b.String()[:at]))
					_, bg, _ := cells[y*w+x].Style.Decompose()
					return bg.Hex() == band.Hex()
				}
			}
			return false
		})
	}
	task := "billing-5e6f7a8b"
	selectSandboxRow(t, a, "t:"+task)
	waitTrue(t, "the selected task is not on the band", func() bool { return banded(task) })
	typeRunes(sc, "N")
	waitTrue(t, "N did not go to the envs", func() bool { return onLoop(a, func() bool { return a.sandboxes.envs.HasFocus() }) })
	waitTrue(t, "the tasks kept their band beside the envs'", func() bool { return !banded(task) })
	typeRunes(sc, "t")
	waitTrue(t, "the band did not come back to the tasks", func() bool { return banded(task) })
	if got := onLoop(a, func() string {
		r, _ := a.sandboxes.pane.table.GetSelection()
		if r < 1 || r > len(a.sandboxes.tasks) {
			return ""
		}
		return a.sandboxes.tasks[r-1].key()
	}); got != "t:"+task {
		t.Fatalf("the task under the cursor became %q", got)
	}
}

// TestAnEmptyLogIsLeftUpwards: k out of a log with nothing in it goes back
// to the panel above, as j came into it - an empty panel is at both ends.
func TestAnEmptyLogIsLeftUpwards(t *testing.T) {
	t.Parallel()
	_, prepare := fakeUnibox(t, nil)
	a, sc, _ := newTestAppSrv(t, prepare)
	waitFor(t, a, sc, "[5]")
	resizeApp(a, sc, 180, 44)
	openSandboxes(t, a, sc)
	waitFor(t, a, sc, "Nothing asked of unibox yet")
	onLoop(a, func() bool { a.sandboxes.focus(a.sandboxes.log); return true })
	sc.InjectKey(tcell.KeyRune, 'k', tcell.ModNone)
	eventually(t, a, "k left the empty log", func() bool { return !a.sandboxes.log.HasFocus() })
	onLoop(a, func() bool { a.sandboxes.focus(a.sandboxes.log); return true })
	sc.InjectKey(tcell.KeyUp, 0, tcell.ModNone)
	eventually(t, a, "the up arrow left the empty log", func() bool { return !a.sandboxes.log.HasFocus() })
}

// TestARunningTaskIsGoneToInRex: a task resumed in a Rex tab is at work
// there, and resuming it again brings that tab forward in the app rather
// than starting the agent a second time.
func TestARunningTaskIsGoneToInRex(t *testing.T) {
	t.Parallel()
	r := muxtest.NewRex(t)
	_, prepare := fakeUnibox(t, nil)
	a, sc, _ := newTestAppSrv(t, prepare, func(a *App) { a.findRex = func() *mux.Client { return r.RexClient(true) } })
	openSandboxes(t, a, sc)
	selectSandboxRow(t, a, "t:gateway-1a2b3c4d")
	typeRunes(sc, "r")
	waitFor(t, a, sc, "Resume rate with Claude Code · where")
	pickPlace(t, a, sc, "claude", "Rex Tab")
	waitEditorState(t, a, func() bool { return strings.Contains(a.transient, "opened Claude Code in Rex: web/rate") })

	selectSandboxRow(t, a, "t:gateway-1a2b3c4d")
	typeRunes(sc, "r")
	waitEditorState(t, a, func() bool { return strings.Contains(a.transient, "went to Claude Code") })
	var calls []muxtest.RexCall
	r.Calls(t, &calls)
	made, shown := 0, 0
	for _, call := range calls {
		switch {
		case call.Args[0] == "run":
			made++
		case reflect.DeepEqual(call.Args, []string{"do", "session.select", "session_id=session:here", "window_id=window:block:1"}):
			shown++
		}
	}
	if made != 1 || shown != 2 {
		t.Fatalf("made %d blocks and showed one %d times: %v", made, shown, calls)
	}
}

// TestATaskStartedInRexIsFound: an agent unagit did not start - unibox
// resume typed into a Rex terminal - is found by its run's process, its
// session shown under WHERE, and f - Go to Agent - goes there.
func TestATaskStartedInRexIsFound(t *testing.T) {
	t.Parallel()
	r := muxtest.NewRex(t)
	block, err := r.RexClient(true).Open(mux.Tab, t.TempDir(), "zsh", exec.Command("zsh"))
	if err != nil {
		t.Fatal(err)
	}
	r.RexProcess(t, block, 1) // the fixture's run of gateway-1a2b3c4d
	_, prepare := fakeUnibox(t, nil)
	a, sc, _ := newTestAppSrv(t, prepare, func(a *App) { a.findRex = func() *mux.Client { return r.RexClient(true) } })
	resizeApp(a, sc, 180, 44)
	openSandboxes(t, a, sc)
	waitFor(t, a, sc, "WHERE")
	waitFor(t, a, sc, "Rex · here")
	selectSandboxRow(t, a, "t:gateway-1a2b3c4d")
	typeRunes(sc, "f")
	waitEditorState(t, a, func() bool { return strings.Contains(a.transient, "went to Claude Code · rate in Rex") })
	var calls []muxtest.RexCall
	r.Calls(t, &calls)
	made, shown := 0, false
	for _, call := range calls {
		made += map[bool]int{true: 1}[call.Args[0] == "run"]
		shown = shown || reflect.DeepEqual(call.Args, []string{"do", "session.select", "session_id=session:here", "window_id=window:" + block})
	}
	if made != 1 || !shown {
		t.Fatalf("made %d blocks, shown %v: %v", made, shown, calls)
	}
}

// TestATasksOwnAgentResumesFirst: typing a place finds the task's own
// agent there first - billing's is Copilot, though Claude Code comes first
// in the sandbox - and naming another agent still finds that one.
func TestATasksOwnAgentResumesFirst(t *testing.T) {
	t.Parallel()
	r := muxtest.NewRex(t)
	_, prepare := fakeUnibox(t, nil)
	a, sc, _ := newTestAppSrv(t, prepare, func(a *App) { a.findRex = func() *mux.Client { return r.RexClient(true) } })
	resizeApp(a, sc, 180, 44)
	openSandboxes(t, a, sc)
	selectSandboxRow(t, a, "t:billing-5e6f7a8b")
	sc.InjectKey(tcell.KeyEnter, 0, tcell.ModAlt)
	waitFor(t, a, sc, "Actions · ")
	order := func(query string, want ...string) {
		t.Helper()
		typeRunes(sc, query)
		waitFor(t, a, sc, want[len(want)-1])
		text := a.screenText(sc)
		at := -1
		for _, w := range want {
			i := strings.Index(text, w)
			if i < at {
				t.Fatalf("%q: %q is not after the one before:\n%s", query, w, text)
			}
			at = i
		}
		for range query {
			sc.InjectKey(tcell.KeyBackspace2, 0, tcell.ModNone)
		}
		waitGone(t, a, sc, want[0])
	}
	order("resume split", "Resume with Copilot CLI in Rex Vertical Split", "Resume with Copilot CLI in Rex Horizontal Split",
		"Resume with Claude Code in Rex Vertical Split")
	order("cc split", "Resume with Claude Code in Rex Vertical Split", "Resume with Claude Code in Rex Horizontal Split")
}

// TestARepositoryAtWorkInATaskStartsATaskBesideIt: unibox names a task it
// is not given a name for after its repositories and refuses it while an
// agent runs there; unagit asks, and starts a task of its own beside it.
func TestARepositoryAtWorkInATaskStartsATaskBesideIt(t *testing.T) {
	t.Parallel()
	fake, prepare := fakeUnibox(t, map[string]uniboxtest.Answer{
		"task check * --json": uniboxtest.JSON(`{"api_version":2,"ready":true,"needs":[],"repositories":[]}`),
	})
	a, sc, _ := newTestAppSrv(t, prepare)
	waitFor(t, a, sc, "acme/gateway")
	p := newRealProject(t, a, "acme/gateway")
	changeOnLoop(a, a.refreshDisk)
	fake.Answer(t, "sandbox ls --json", `{"api_version":2,"sandboxes":[
{"name":"web","env":"web","agent":"claude","agents":{"claude":["claude"]},"state":"running",
 "tasks":[{"id":"gateway-1a2b3c4d","sandbox":"web","directory":"/work/gateway-1a2b3c4d","agent":"claude","state":"ready",
   "repositories":[{"name":"gateway","url":"https://gl.test/acme/gateway.git","branch":"main","host_path":"`+p.clone+`","mounted":true}]},
  {"id":"gateway-2","sandbox":"web","directory":"/work/gateway-2","agent":"claude","state":"ready","repositories":[]}],
 "runs":[{"id":"r1","sandbox":"web","task":"gateway-1a2b3c4d","agent":"claude","pid":1,"since":"2026-10-19T08:00:00Z"}]}]}`)
	pickMuxAction(t, a, sc, "Sandbox with Claude Code…")
	waitFor(t, a, sc, "acme/gateway with Claude Code in web · where")
	pickPlace(t, a, sc, "claude", "This Terminal")
	waitFor(t, a, sc, "Start a new task, gateway-3, beside it?")
	if fake.Called("run --repo " + p.clone + " -s web --agent claude") {
		t.Fatal("started into the task at work")
	}
	typeRunes(sc, string(buttonKeys([]string{"Start New Task"})[0]))
	waitCalled(t, a, fake, "run --repo "+p.clone+" --task gateway-3 -s web --agent claude")
}

// TestARunningTaskIsTheStartsOwnOnlyOnItsRepositoriesAndBranches: a task
// at work is the start's when it has every repository the start names, on
// the branch the start - or the checkout - is on, in the same sandbox.
func TestARunningTaskIsTheStartsOwnOnlyOnItsRepositoriesAndBranches(t *testing.T) {
	t.Parallel()
	// Absolute on every system: a path without its drive is none on Windows.
	src := t.TempDir()
	gateway, other, idle := filepath.Join(src, "gateway"), filepath.Join(src, "other"), filepath.Join(src, "idle")
	box := unibox.Sandbox{Name: "web", Tasks: []unibox.Task{
		{ID: "gateway-1a2b3c4d", Repositories: []unibox.Repository{{Name: "gateway", URL: "https://gl.test/acme/gateway.git", Branch: "main", HostPath: gateway, Mounted: true}}},
		{ID: "billing-5e6f7a8b", Repositories: []unibox.Repository{{Name: "billing", URL: "https://gl.test/acme/billing.git", Branch: "fix/round"}}},
		{ID: "idle-00000000", Repositories: []unibox.Repository{{Name: "idle", HostPath: idle, Mounted: true}}},
	}, Runs: []unibox.Run{{Task: "gateway-1a2b3c4d"}, {Task: "billing-5e6f7a8b"}}}
	onMain := func(string) string { return "main" }
	for _, c := range []struct {
		start unibox.Start
		want  string
	}{
		{unibox.Start{Sandbox: "web", Dirs: []string{gateway}}, "gateway-1a2b3c4d"},
		{unibox.Start{Sandbox: "web", Dirs: []string{gateway}, Branch: "feat/x"}, ""},
		{unibox.Start{Sandbox: "api", Dirs: []string{gateway}}, ""},
		{unibox.Start{Sandbox: "web", Dirs: []string{gateway, other}}, ""},
		{unibox.Start{Sandbox: "web", Dirs: []string{idle}}, ""},
		{unibox.Start{Sandbox: "web", Repos: []unibox.StartRepo{{Source: "https://GL.test/acme/billing", Branch: "fix/round"}}}, "billing-5e6f7a8b"},
		{unibox.Start{Sandbox: "web", Repos: []unibox.StartRepo{{Source: "https://gl.test/acme/billing.git", Branch: "main"}}}, ""},
		{unibox.Start{Sandbox: "web", Repos: []unibox.StartRepo{{Source: "billing"}}}, "billing-5e6f7a8b"},
		{unibox.Start{Sandbox: "web", Repos: []unibox.StartRepo{{Source: "notes"}}}, ""},
	} {
		_, got, _ := runningTaskOf([]unibox.Sandbox{box}, c.start, onMain)
		if got.ID != c.want {
			t.Errorf("%+v: %q, want %q", c.start, got.ID, c.want)
		}
	}
	// The checkout moved to another branch: unibox names another task.
	if _, got, ok := runningTaskOf([]unibox.Sandbox{box}, unibox.Start{Sandbox: "web", Dirs: []string{gateway}}, func(string) string { return "feat/y" }); ok {
		t.Errorf("a checkout on another branch is the task at work on main: %s", got.ID)
	}
	if got := freeTaskName([]unibox.Sandbox{box, {Tasks: []unibox.Task{{ID: "x", Alias: "gateway-2"}}}}, box.Tasks[0]); got != "gateway-3" {
		t.Errorf("free name %q", got)
	}
	if got := freeTaskName(nil, unibox.Task{ID: "gateway-1a2b3c4d", Alias: "rate"}); got != "rate-2" {
		t.Errorf("free name of a renamed task %q", got)
	}
}

// TestALockedTaskWearsALockAndIsNotRemoved: the tasks say when each was
// made; a locked one wears a red lock before its name and its detail says
// so; Ctrl-L unlocks it, or locks another, and d on a locked one says it
// is locked rather than asking to remove it.
func TestALockedTaskWearsALockAndIsNotRemoved(t *testing.T) {
	t.Parallel()
	boxes := uniboxtest.Overview()["sandbox ls --json"].Out
	created := time.Now().Add(-3 * time.Hour).UTC().Format(time.RFC3339)
	boxes = strings.Replace(boxes, `"alias":"rate",`, `"alias":"rate","locked":true,"created":"`+created+`",`, 1)
	fake, prepare := fakeUnibox(t, map[string]uniboxtest.Answer{
		"sandbox ls --json":                   uniboxtest.JSON(boxes),
		"task unlock gateway-1a2b3c4d --json": uniboxtest.OK("task rate is unlocked"),
		"task lock billing-5e6f7a8b --json":   uniboxtest.OK("task billing-5e6f7a8b is locked"),
	})
	a, sc, _ := newTestAppSrv(t, prepare)
	resizeApp(a, sc, 180, 44)
	openSandboxes(t, a, sc)
	waitFor(t, a, sc, "CREATED")
	waitFor(t, a, sc, "3h ago")
	waitFor(t, a, sc, glyphLocked+" rate")
	assertLegible(t, a, sc, "a locked task")

	selectSandboxRow(t, a, "t:gateway-1a2b3c4d")
	waitDetail(t, a, "kept from removal")
	typeRunes(sc, "d")
	waitFor(t, a, sc, "is locked, kept from removal")
	closeMessage(t, a, sc)
	sc.InjectKey(tcell.KeyCtrlL, 0, tcell.ModCtrl)
	waitCalled(t, a, fake, "task unlock gateway-1a2b3c4d --json")

	selectSandboxRow(t, a, "t:billing-5e6f7a8b")
	sc.InjectKey(tcell.KeyCtrlL, 0, tcell.ModCtrl)
	waitCalled(t, a, fake, "task lock billing-5e6f7a8b --json")
}

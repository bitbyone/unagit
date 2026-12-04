package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// tab describes one of the top level views. short is its title where the
// terminal is too narrow for them all.
type tab struct {
	page         string
	key          rune
	title, short string
}

// The screens are numbered: letters are the lists' own, and R refreshes.
// Settings is not one of them - it is what the others are configured in -
// so it stands apart at the bar's right end, on a letter of its own that
// no list takes.
var tabs = []tab{
	{pageProjects, '1', "Repositories", "Repos"},
	{pageMRs, '2', "Merge requests", "MRs"},
	{pageWorktrees, '3', "Worktrees", "Worktrees"},
	{pageActivity, '4', "Activity", "Activity"},
	{pageSandboxes, '5', "Sandboxes", "Boxes"},
	{pageBoard, '6', "Board", "Board"},
	{pageSettings, 'S', "Settings", "Settings"},
}

// tabSpan is where a tab is drawn on the bar, from one column up to another.
type tabSpan struct {
	page     string
	from, to int
}

// tabAt is the tab drawn at a column of the bar, or "".
func (a *App) tabAt(x int) string {
	for _, s := range a.tabSpans {
		if x >= s.from && x < s.to {
			return s.page
		}
	}
	return ""
}

// settingsTab is how a message points at Settings.
const settingsTab = "Settings [S]"

// tabOff says whether a tab is there but has nothing to show: Sandboxes
// without unibox. It is drawn grey and can still be gone to, where it
// says why it is empty.
func (a *App) tabOff(t tab) bool {
	return t.page == pageSandboxes && !a.uniboxOn()
}

// drawTabs renders the tab bar, highlighting the visible page. Where the
// titles do not fit, the short ones stand in; where even those do not, the
// keys lose their brackets.
func (a *App) drawTabs() {
	current := a.currentTab()
	shown := tabs
	if a.solo != nil {
		shown = soloTabs
	}
	// A tab reads as a panel's title does: its icon where the terminal has
	// a Nerd Font, its name, and the key that reaches it after the name, in
	// brackets and quieter - or bare where the bar is tight, and without
	// the icon where even that does not fit.
	iconless := false
	tabParts := func(t tab, short, tight bool) (name, key string) {
		name = t.title
		if short {
			name = t.short
		}
		if icon := columnIcons[t.title]; icon != "" && !iconless {
			name = icon + " " + name
		}
		if tight {
			return name, string(t.key)
		}
		return name, "[" + string(t.key) + "]"
	}
	// The sandbox unibox works in when not told - and every Sandbox with…
	// across unagit with it - inside the Sandboxes tab, after its key and
	// quieter than its name, so it is known before an agent is started
	// there and still reads as part of the tab.
	sandboxCtx := a.sandboxContextBadge()
	context := func(t tab) string {
		if t.page != pageSandboxes || sandboxCtx == "" {
			return ""
		}
		return " " + sandboxCtx
	}
	label := func(t tab, short, tight bool) string {
		name, key := tabParts(t, short, tight)
		return " " + name + " " + key + context(t) + " "
	}
	// One dot and a number after the Activity tab, from every screen: how
	// much has happened since it was last looked at - a watch's news, a
	// pipeline begun, an agent come to wait, all one count. Always the
	// colour of something under way, never a warning: it says there is
	// news, not what kind, which the screen itself tells.
	badge := ""
	if n := a.activityNews(); n > 0 {
		badge = fmt.Sprintf("%s%d", glyphDot, n)
	}
	// After Repositories the same, for what changed in the clones and
	// worktrees since its Changes were last looked at.
	changes := ""
	if a.solo == nil {
		if n := a.feedNews(); n > 0 {
			changes = fmt.Sprintf("%s%d", glyphDot, n)
		}
	}
	// And after the Sandboxes tab, in the colour of a problem, how many
	// things the sandboxes still lack: news the screen itself would only
	// tell once opened.
	problems := ""
	if n := a.sandboxProblems(); n > 0 {
		problems = fmt.Sprintf("%s%d", glyphTabProblem, n)
	}
	badgesWidth := 0
	if badge != "" {
		badgesWidth = cells(badge) + 1
	}
	if problems != "" {
		badgesWidth += cells(problems) + 1
	}
	if changes != "" {
		badgesWidth += cells(changes) + 1
	}
	short, tight := false, false
	// Settings is held apart from the screens by at least a separator's
	// room.
	width := func(short, tight bool) int {
		width := 1 + badgesWidth + 2
		for _, t := range shown {
			width += cells(label(t, short, tight)) + 1
		}
		return width
	}
	fits := func(short, tight bool) bool {
		return a.tabsWidth == 0 || width(short, tight) <= a.tabsWidth
	}
	switch {
	case fits(false, false):
	case fits(true, false):
		short = true
	default:
		short, tight = true, true
		iconless = !fits(true, true)
	}
	var parts []string
	var partPages []string
	var partWidths []int
	settings, settingsWidth := "", 0
	for _, t := range shown {
		w := cells(label(t, short, tight))
		// tview reads "[P]" as a colour tag, so the brackets have to be escaped.
		var text string
		switch {
		case t.page == current:
			name, key := tabParts(t, short, tight)
			text = fmt.Sprintf("[%s::br]%s[-:-:-]", colTabActive.String(), tview.Escape(" "+name+" "+key))
			if ctx := context(t); ctx != "" {
				// On the band, not reversed: reversing would make the
				// quieter ink the band's colour.
				if ink := role("tabs.context_on"); ink != tcell.ColorDefault {
					text += fmt.Sprintf("[%s:%s:-]%s[-:-:-]", ink.String(), colTabActive.String(), tview.Escape(ctx))
				} else {
					text += fmt.Sprintf("[%s::r]%s[-:-:-]", colTabActive.String(), tview.Escape(ctx))
				}
			}
			text += fmt.Sprintf("[%s::br] [-:-:-]", colTabActive.String())
		case a.tabOff(t):
			text = fmt.Sprintf("[%s]%s[-]", role("tabs.off").String(), tview.Escape(label(t, short, tight)))
		default:
			// The name in the tabs' accent, the key quieter after it: the
			// names are what is read.
			name, key := tabParts(t, short, tight)
			text = fmt.Sprintf(" [%s]%s[-] [%s]%s[-]", role("tabs.name").String(), tview.Escape(name), role("tabs.key").String(), tview.Escape(key))
			if ctx := context(t); ctx != "" {
				text += fmt.Sprintf("[%s]%s[-]", role("tabs.context").String(), tview.Escape(ctx))
			}
			text += " "
		}
		if t.page == pageActivity && badge != "" {
			// Outside the tab's own band, a cell off it, on the screen's
			// background whatever the tab's style.
			text += "[" + role("tabs.new").String() + ":" + colBackground.String() + ":b] " + esc(badge) + "[-:-:-] "
			w += cells(badge) + 2
		}
		if t.page == pageProjects && changes != "" {
			text += "[" + role("tabs.new").String() + ":" + colBackground.String() + ":b] " + esc(changes) + "[-:-:-] "
			w += cells(changes) + 2
		}
		if t.page == pageSandboxes && problems != "" {
			text += "[" + role("tabs.problem").String() + ":" + colBackground.String() + ":b] " + esc(problems) + "[-:-:-] "
			w += cells(problems) + 2
		}
		if t.page == pageSettings {
			settings, settingsWidth = text, w
			continue
		}
		parts = append(parts, text)
		partPages = append(partPages, t.page)
		partWidths = append(partWidths, w)
	}
	// The room left between the screens and Settings, which keeps to the
	// right end.
	gap := 1
	if a.tabsWidth > 0 {
		used := 1 + len(parts) - 1
		for _, t := range shown {
			used += cells(label(t, short, tight))
		}
		if badge != "" {
			used += cells(badge) + 2
		}
		if problems != "" {
			used += cells(problems) + 2
		}
		// A cell kept free at the end, as at the start.
		gap = max(1, a.tabsWidth-used-1)
	}
	// Where each tab is on the bar, for a click: one cell in, a separator
	// between, Settings after the gap.
	a.tabSpans = a.tabSpans[:0]
	x := 1
	for i, page := range partPages {
		a.tabSpans = append(a.tabSpans, tabSpan{page, x, x + partWidths[i]})
		x += partWidths[i] + 1
	}
	if settings != "" {
		at := x - 1 + gap
		a.tabSpans = append(a.tabSpans, tabSpan{pageSettings, at, at + settingsWidth})
	}
	a.tabs.SetText(" " + strings.Join(parts, fmt.Sprintf("[%s]%s[-]", colTabSeparator.String(), glyphTabSeparator)) + strings.Repeat(" ", gap) + settings)
}

// sandboxContextBadge is unibox's context as the Sandboxes tab wears it:
// the sandbox, or the env whose sandbox is to be made; empty while none is
// chosen or unibox is off.
func (a *App) sandboxContextBadge() string {
	if !a.uniboxOn() || !a.ubx.read || a.ubx.err != nil || a.ubx.overview.Context.Name() == "" {
		return ""
	}
	return glyphDot + " " + contextWords(a.ubx.overview.Context)
}

// currentTab returns the page name of the visible tab, ignoring modals.
func (a *App) currentTab() string {
	if a.tab == "" {
		return pageProjects
	}
	return a.tab
}

// switchTab shows one of the main pages.
func (a *App) switchTab(page string) {
	if a.solo != nil {
		a.switchSoloTab(page)
		return
	}
	if a.currentTab() == pageActivity && page != pageActivity {
		a.activityLeft = time.Now()
	}
	if a.currentTab() == pageProjects && page != pageProjects && a.feed.on {
		a.leaveFeed()
	}
	a.tab = page
	a.agentsInFront.Store(page == pageActivity)
	a.pages.SwitchToPage(page)
	a.refreshZoxide()
	// What is open was last read on the timer, which can be seconds behind
	// an editor that quit while another tab was in front; a list is not
	// shown with marks of it.
	if page == pageProjects || page == pageMRs || page == pageWorktrees {
		a.refreshOpenEditors()
	}
	switch page {
	case pageProjects:
		a.tv.SetFocus(a.projectsPane.focusTarget())
		a.refreshLocal()
		if a.feed.on && a.currentTab() == pageProjects {
			a.visitFeed()
			a.projectsPane.reload()
		}
	case pageMRs:
		a.tv.SetFocus(a.mrsPane.focusTarget())
		a.refreshLocal()
	case pageWorktrees:
		a.tv.SetFocus(a.worktreesPane.focusTarget())
		a.refreshLocal()
	case pageActivity:
		a.visitActivity()
		a.activity.focusAgain()
	case pageSettings:
		a.tv.SetFocus(a.settings.focusTarget())
	case pageSandboxes:
		a.sandboxes.sync()
		a.sandboxes.focusAgain()
		if a.uniboxOn() {
			a.visitSandboxes()
		}
	case pageBoard:
		a.board.reload()
		if a.board.filtering {
			a.tv.SetFocus(a.board.filter)
		} else {
			a.tv.SetFocus(a.board.canvas)
		}
	}
	a.drawTabs()
	if a.helpHint != nil {
		if page == pageSettings {
			a.helpHint.SetText(litHint("? help"))
		} else {
			a.helpHint.SetText("")
		}
	}
	a.clearSaid()
}

// startTab is the screen unagit opens on (Settings › General › Start on).
func (a *App) startTab() string {
	for _, t := range tabs {
		if t.page == startPages[a.cfg.StartOn] && t.page != pageSettings {
			return t.page
		}
	}
	return pageProjects
}

// startPages are the screens Start on can name, by the word config.yaml
// keeps.
var startPages = map[string]string{
	"repositories": pageProjects, "merge_requests": pageMRs, "worktrees": pageWorktrees,
	"activity": pageActivity, "sandboxes": pageSandboxes, "board": pageBoard,
}

// tabKey switches tabs when the event is one of the tab shortcuts.
func (a *App) tabKey(r rune) bool {
	for _, t := range tabs {
		if t.key == r {
			a.switchTab(t.page)
			return true
		}
	}
	return false
}

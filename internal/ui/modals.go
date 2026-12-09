package ui

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/tobola/unagit/internal/fuzzy"
)

// ------------------------------------------------------------------ help

// --------------------------------------------------------------- confirm

// confirm shows a yes/no dialog for something destructive.
func (a *App) confirm(title, body string, warnings []string, onYes func()) {
	a.confirmWith(title, body, "Delete", warnings, onYes)
}

// confirmWith shows a yes/no dialog whose accepting button says what it does.
func (a *App) confirmWith(title, body, accept string, warnings []string, onYes func()) {
	a.confirmChoices(title, body, warnings, []choice{{accept, onYes}})
}

// choice is one of the buttons a confirmation accepts with.
type choice struct {
	label string
	run   func()
}

// confirmChoices is a confirmation with more than one way to go on - Push
// or Force Push - each its own button, Cancel before them. y accepts only
// where there is a single choice.
func (a *App) confirmChoices(title, body string, warnings []string, choices []choice) {
	a.confirmChoicesBack(title, body, warnings, choices, nil)
}

// confirmChoicesBack is confirmChoices for a question asked over a list
// the user came from: Cancel, Esc, n and q go back to it with back.
func (a *App) confirmChoicesBack(title, body string, warnings []string, choices []choice, back func()) {
	if back == nil {
		back = a.peekBack()
	}
	cancel := func() {
		a.closeModal(pageConfirm)
		if back != nil {
			back()
		}
	}
	text := body
	if len(warnings) > 0 {
		text += "\n\n" + tag(colBad) + "Careful:" + tagEnd + "\n"
		for _, w := range warnings {
			text += "  " + tag(colBad) + "!" + tagEnd + " " + tview.Escape(w) + "\n"
		}
	}
	labels := []string{"Cancel"}
	for _, c := range choices {
		labels = append(labels, c.label)
	}
	keys := buttonKeys(labels)
	marked := make([]string, len(labels))
	for i, label := range labels {
		marked[i] = markKey(label, keys[i])
	}
	modal := tview.NewModal().
		SetText(text).
		AddButtons(marked).
		SetDoneFunc(func(i int, label string) {
			if i < 1 || i > len(choices) {
				cancel()
				return
			}
			a.closeModal(pageConfirm)
			choices[i-1].run()
		})
	modal.SetTextColor(colText)
	modal.SetButtonActivatedStyle(styleSelected)
	box(modal.Box, title)
	modal.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
		if ev.Key() == tcell.KeyEsc {
			cancel()
			return nil
		}
		if ev.Key() != tcell.KeyRune || ev.Modifiers()&(tcell.ModCtrl|tcell.ModAlt) != 0 {
			return ev
		}
		key := unicode.ToLower(ev.Rune())
		if key == keys[0] || key == 'n' || key == 'q' {
			cancel()
			return nil
		}
		for i, c := range choices {
			if key == keys[i+1] || key == 'y' && len(choices) == 1 {
				a.closeModal(pageConfirm)
				c.run()
				return nil
			}
		}
		return ev
	})

	hint := "c cancel"
	for i, c := range choices {
		hint += fmt.Sprintf(" · %c %s", keys[i+1], strings.ToLower(c.label))
	}
	a.pages.AddPage(pageConfirm, modalFull(&confirmationHint{Modal: modal, hint: hint}), true, true)
	a.tv.SetFocus(modal)
}

// ---------------------------------------------------------------- picker

type pickItem struct {
	Label string
	Sub   string
	// SubRole colours Sub, which is otherwise dim: a state that is the
	// point of the row, such as a host allowed or denied.
	SubRole string
	// About is what the item is, in a sentence, for a picker that explains
	// its items; it is searched as well. AboutMarkup, when set, is the
	// same with colours, drawn in its place.
	About       string
	AboutMarkup string
	Data        any
	// Hidden keeps the item out of the list until something is typed: one
	// of many alike, looked for by name rather than walked past.
	Hidden bool
	// Aliases are short words it is found by besides its name - cc for
	// Claude Code - and Prefer orders it among items found equally well,
	// the lower first.
	Aliases []string
	Prefer  int
	// Rule is a row that is not an item: a line between the sections of a
	// list, drawn as its Label is. The cursor steps over it, and a filter
	// hides it, since what it parts is no longer in order.
	Rule bool
	// Pills, when set, draws again the pills of the row PillsAt cells in,
	// on behind: on the cursor's band or a mark's, the list paints its own
	// fill over theirs (bandedList).
	Pills   func(behind string) string
	PillsAt int
}

// wordsMatch says whether every word of the query is an alias of the item,
// or the start of one, or the start of a word of its name; and how many
// words of the name none of them starts - the fewer, the closer the name.
func wordsMatch(query string, it pickItem) (bool, int) {
	words := strings.FieldsFunc(strings.ToLower(plainText(it.Label)), func(r rune) bool {
		return r == ' ' || r == '/' || r == '-' || r == '·'
	})
	typed := strings.Fields(strings.ToLower(query))
	for _, q := range typed {
		found := false
		for _, w := range append(words, it.Aliases...) {
			if strings.HasPrefix(strings.ToLower(w), q) {
				found = true
				break
			}
		}
		if !found {
			return false, 0
		}
	}
	rest := 0
	for _, w := range words {
		said := false
		for _, q := range typed {
			said = said || strings.HasPrefix(w, q)
		}
		if !said {
			rest++
		}
	}
	return true, rest
}

// showPicker opens a fuzzy-filtered single choice list.
//
// Like the main lists it has two modes, and it opens in the list one: j/k move,
// Enter picks, / starts the filter, Esc there goes back to the list, and Esc
// in the list closes the modal. Opening on the filter made every letter a
// search, so the keys the footer offers did nothing until Esc.
func (a *App) showPicker(title string, items []pickItem, onSelect func(pickItem)) {
	a.showPickerActions(title, items, onSelect, nil, nil)
}

// showPickerActions is showPicker with two extra, optional keys available
// while browsing (not filtering): 'n' calls onNew instead of picking
// anything, and 'd' calls onDelete with the highlighted item instead of
// onSelect. Both dismiss the picker first, the same order choose() uses, so
// whatever dialog they open lands cleanly on the page underneath. Either may
// be nil, in which case its key does nothing - the callers that only need a
// plain choice list are unaffected.
func (a *App) showPickerActions(title string, items []pickItem, onSelect func(pickItem), onNew func(), onDelete func(pickItem)) {
	a.showPickerWith(title, items, pickerOptions{onNew: onNew, onDelete: onDelete}, onSelect)
}

// showPickerAt is showPicker with the cursor on items[start] rather than the
// first one, for a list whose likely choice is somewhere in the middle.
func (a *App) showPickerAt(title string, items []pickItem, start int, onSelect func(pickItem)) {
	a.showPickerWith(title, items, pickerOptions{start: start}, onSelect)
}

// pickerOptions are the ways a picker can differ from the plain one.
type pickerOptions struct {
	// scope is the section of keybinds.toml the keys are bound in; a
	// dialog without one keeps its keys as they are.
	scope    string
	start    int            // the item the cursor starts on
	onNew    func()         // n while browsing, when set
	onDelete func(pickItem) // d while browsing, when set
	again    rune           // while browsing, picks like Enter: the key that opened it
	// keys are more keys while browsing, each acting on the item under the
	// cursor, the picker closed first; written as an action's key is.
	keys []pickKey
	// footer replaces the hint of what Enter does, for a picker whose Enter
	// is not a choice (onSelect nil).
	enterHint string
	// pack sizes the picker to what it holds - as wide as its longest row,
	// as tall as its rows - rather than to most of the screen, so short rows
	// are not left at the edge of a wide empty box.
	pack bool
	// wide is a picker with many keys: most of the screen across, so their
	// hints stay on a line or two.
	wide bool
	// relabel, when set, writes the items' labels again for a row of width
	// cells, whenever the picker is drawn at a width it was not before - a
	// list whose columns follow the terminal.
	relabel func(items []pickItem, width int)
	// explain keeps a pane at the bottom with the About of the item under
	// the cursor, so the items themselves can be named in a word.
	explain bool
	// back, when set, is where Esc goes after closing the picker: a list
	// opened from another goes back to it.
	back func()
	// page is the page the picker is put on; "" is the picker's own. An
	// action picker over a dialog takes another, so the dialog stays.
	page string
	// enterName and enterAbout name what Enter does to an item, for the
	// item's actions (Alt-Enter); unset, Enter is not offered there.
	enterName, enterAbout string
	// enterMarked lets Enter go on while items are marked, for a picker
	// whose Enter takes the marked when there are any (a new task's
	// repositories); otherwise Enter works on one item and says so.
	enterMarked bool
	// same tells whether two items are the same thing, for a picker whose
	// items are put again while it is open: the cursor stays on it. Unset,
	// the labels are compared.
	same func(a, b pickItem) bool
	// filter opens the picker typing into its filter rather than on the
	// list. Only the action pickers do: an action is looked for by name
	// more often than walked to.
	filter bool
	// walked is a picker opened on its filter whose list is walked as
	// well: Esc goes to the list, for j and k, rather than closing it.
	walked bool
	// query is the filter as it opens, typed already: a picker opened again
	// in place of itself keeps what was being looked for.
	query string
	// searched hears the filter whenever it changes, for a picker that
	// asks elsewhere for more of what is typed (Find Repository…).
	searched func(query string)
	// preview hears every item the cursor comes to, and cancel that the
	// picker was closed without a choice - so an item can be tried on the
	// screen behind and taken back.
	preview func(it pickItem, query string)
	cancel  func()
	// bright leaves the screen behind undimmed and sets the picker apart
	// on a background of its own instead: for a picker whose items are
	// tried on that screen.
	bright bool
	// header names the columns of a picker whose items are a table's rows
	// (pickTable), on a line of its own over them.
	header string
	// tabs parts what a picker lists into sections shown one at a time, as
	// the main screens are tabs: a strip over the list names them, and Tab,
	// Shift-Tab or a section's number opens the picker again on another.
	tabs *pickTabs
	// onList opens the picker on its list even with a query typed: one
	// opened again as it was left (back.go).
	onList bool
	// marks lets space mark items, as it marks rows in every list: the
	// marks' band, the cursor on to the next, the count in the title, and
	// Esc clearing them before it closes the picker. Keys read them there.
	marks *pickMarks
	// embed makes the picker a screen rather than a dialog over one.
	embed *embedding
}

// embedding is a picker that is a screen of its own - a tab of unagit
// standalone - rather than a dialog: it fills its page, never closes, and
// whatever its keys open goes over it. Opened again, it takes its own place
// back. The keys it has no use for are the screen's, and so is :.
type embedding struct {
	page string
	// screen names the screen and lists what it can do.
	screen func() (string, []uiAction)
	// shown tells whether the page is the one in front now; a picker read
	// again behind another tab takes no keys from it.
	shown func() bool
	// cursor is handed, by a tab that can be read again with its cursor
	// where it was, how to tell what the cursor is on now: the log's
	// commit, by its hash.
	cursor func(on func() string)
	// keeps are the screen's keys that mean the same on every tab, whatever
	// the tab would do with them: its own action on one is left keyless,
	// found in the action pickers instead.
	keeps []string
}

// keyless is a tab's key as the tab may use it: none when the screen keeps
// it, and any key outside an embedding.
func (e *embedding) keyless(keys string) string {
	if e != nil && slices.Contains(e.keeps, keys) {
		return ""
	}
	return keys
}

// keylessActions is acts with the keys the screen keeps taken off.
func (e *embedding) keylessActions(acts []uiAction) []uiAction {
	if e == nil || len(e.keeps) == 0 {
		return acts
	}
	out := make([]uiAction, len(acts))
	for i, act := range acts {
		act.keys = e.keyless(act.keys)
		out[i] = act
	}
	return out
}

// pickMarks are the items marked in a picker that lets them be, by their
// place among its items. The keys read them - what they act on, and
// whether they are offered - and whoever opened the picker keeps them, so
// that it opens again with the same marked.
type pickMarks struct {
	at    map[int]bool
	items []pickItem
}

// marked are the items marked, in the picker's order.
func (m *pickMarks) marked() []pickItem {
	if m == nil {
		return nil
	}
	var out []pickItem
	for i, it := range m.items {
		if m.at[i] {
			out = append(out, it)
		}
	}
	return out
}

// count is how many are marked.
func (m *pickMarks) count() int {
	if m == nil {
		return 0
	}
	return len(m.at)
}

// toggle marks an item, or takes its mark off.
func (m *pickMarks) toggle(i int) {
	if m.at[i] {
		delete(m.at, i)
		return
	}
	if m.at == nil {
		m.at = map[int]bool{}
	}
	m.at[i] = true
}

// bandedList is a picker's list with its marked rows on the marks' band,
// painted once the list has drawn: tview's List has no background per
// item.
type bandedList struct {
	*tview.List
	banded func(row int) bool
	// item is the item of a row, for its pills.
	item func(row int) (pickItem, bool)
}

func (l *bandedList) Draw(screen tcell.Screen) {
	l.List.Draw(screen)
	x, y, w, h := l.GetInnerRect()
	offset, _ := l.GetOffset()
	current := l.GetCurrentItem()
	for line := 0; line < h && offset+line < l.GetItemCount(); line++ {
		row := offset + line
		marked := l.banded(row)
		var bg tcell.Color
		switch {
		case marked && row == current:
			_, bg, _ = styleMarkedSelected.Decompose()
		case marked:
			bg = colMarked
		case row == current:
			_, bg, _ = styleSelected.Decompose()
		default:
			continue
		}
		if marked {
			for col := x; col < x+w; col++ {
				r, comb, style, _ := screen.GetContent(col, y+line)
				screen.SetContent(col, y+line, r, comb, style.Background(bg))
			}
		}
		if it, ok := l.item(row); ok && it.Pills != nil && it.PillsAt < w {
			tview.Print(screen, it.Pills(bg.String()), x+it.PillsAt, y+line, w-it.PillsAt, tview.AlignLeft, colText)
		}
	}
}

// pickTable lays rows out as columns under their names, for a picker whose
// items are the rows of a table: each cell is markup already, as wide as
// the widest of its column, two spaces between. A column with nothing in
// any row is left out - a forge that does not say who started a job has no
// column of nobody. It gives the header (pickerOptions.header) and each
// row's label.
func pickTable(heads []string, rows [][]string) (string, []string) {
	widths := make([]int, len(heads))
	used := make([]bool, len(heads))
	for i, h := range heads {
		widths[i] = len([]rune(h))
		used[i] = h == ""
	}
	for _, r := range rows {
		for i, c := range r {
			widths[i] = max(widths[i], tview.TaggedStringWidth(c))
			used[i] = used[i] || strings.TrimSpace(c) != ""
		}
	}
	line := func(cells []string) string {
		var parts []string
		for i, c := range cells {
			if used[i] {
				parts = append(parts, c+strings.Repeat(" ", widths[i]-tview.TaggedStringWidth(c)))
			}
		}
		return strings.TrimRight(strings.Join(parts, "  "), " ")
	}
	names := make([]string, len(heads))
	for i, h := range heads {
		names[i] = esc(h)
	}
	labels := make([]string, len(rows))
	for i, r := range rows {
		labels[i] = line(r)
	}
	return tag(role("column.header")) + line(names) + tagEnd, labels
}

// livePicker is a picker that is open, whose items can be put again while
// it is - a list of something that changes as it is watched. Both run on
// the event loop.
type livePicker struct {
	// open reports whether the picker is still on screen.
	open func() bool
	// set puts new items and a new title in, the cursor kept on the item
	// it was on and the filter kept as typed.
	set func(title string, items []pickItem)
	// setHeader puts new column names in, for rows whose columns widened.
	setHeader func(header string)
	// current is the item under the cursor, false when there is none.
	current func() (pickItem, bool)
}

// widePct is how much of the screen across a wide picker takes.
const widePct = 90

// explainLines is the most an explanation may take; it is a sentence, not a
// paragraph.
const explainLines = 3

// browserKey is a picker's key that opens a page in the browser. The
// browser opens beside unagit, never instead of it, so the list stays open,
// the cursor where it was, and what was opened is said in its edge. Every
// key of a list that opens the browser is made here (TestBrowserKeysStay).
func (a *App) browserKey(keys, hint, name, about string, url func(pickItem) string) pickKey {
	return pickKey{keys: keys, hint: hint, name: name, about: about, stay: true,
		run: func(it pickItem) { a.openWeb(url(it)) }}
}

// pickKey is a key of a picker that acts on the item under the cursor.
type pickKey struct {
	keys string
	// also and id are as an action's (uiAction): more keys the user gave
	// it, and what keybinds.toml calls it when its name will not do.
	also []string
	id   string
	hint string
	// name and about are what the key is called and does, as an action is
	// (uiAction): the item's actions (Alt-Enter) list it by them.
	name, about string
	run         func(pickItem)
	// stay keeps the picker open, the cursor where it was: for a key whose
	// work happens elsewhere, like opening the browser.
	stay bool
	// named, when set, says the name and the about as they are now, for
	// an action that turns into its opposite once done (Watch Merge Request).
	named func() (string, string)
	// when says whether the key can be done with an item: one that cannot
	// is left out of the item's actions. The key still runs, so that it
	// says why not. nil is always.
	when func(pickItem) bool
	// marked is a key that acts on the items marked when some are, as
	// well as on the one under the cursor. While any is marked, only such
	// keys are offered and hinted; the others - and Enter - work on one
	// item, and say so instead (pickerOptions.marks).
	marked bool
	// markedOnly is a key for the marked alone, like a squash: hinted
	// only while something is marked.
	markedOnly bool
	// empty runs the key with nothing under the cursor as well, given no
	// item: a key of the list's own rather than of an item, like adding to
	// a list that has nothing in it yet.
	empty bool
}

// pickTabs are the sections of a picker (pickerOptions.tabs): their
// names, how many items each holds, the one shown, and how to open the
// picker on another.
type pickTabs struct {
	names  []string
	counts []int
	at     int
	open   func(at int)
	// rows and width are the most rows any section has and its widest
	// row: every section is drawn that big, so the dialog keeps its size
	// from tab to tab.
	rows, width int
}

// strip is the line of the sections as the tab bar draws the main
// screens: the one shown on the tabs' band, the others named in the tabs'
// accent, each with its count and the number that reaches it.
func (t *pickTabs) strip() string {
	var parts []string
	for i, name := range t.names {
		count := ""
		if i < len(t.counts) {
			count = fmt.Sprintf(" %d", t.counts[i])
		}
		key := fmt.Sprintf("[%d]", i+1)
		if i == t.at {
			parts = append(parts, fmt.Sprintf("[%s::br] %s%s %s [-:-:-]", colTabActive.String(), esc(name), count, esc(key)))
			continue
		}
		parts = append(parts, fmt.Sprintf(" [%s]%s[-][%s]%s[-] [%s]%s[-] ", role("tabs.name").String(), esc(name), colMuted.String(), count, role("tabs.key").String(), esc(key)))
	}
	return strings.Join(parts, fmt.Sprintf("[%s]%s[-]", colTabSeparator.String(), glyphTabSeparator))
}

// under is the section drawn at column x of the strip, or -1: each is its
// name, count and key padded by a space, and a separator between them.
func (t *pickTabs) under(x int) int {
	at := 0
	for i, name := range t.names {
		count := ""
		if i < len(t.counts) {
			count = fmt.Sprintf(" %d", t.counts[i])
		}
		width := cells(" " + name + count + fmt.Sprintf(" [%d] ", i+1))
		if x >= at && x < at+width {
			return i
		}
		at += width + cells(glyphTabSeparator)
	}
	return -1
}

// tabStrip is the strip of a picker's sections, which a click on one
// opens as its number would.
type tabStrip struct {
	*tview.TextView
	tabs *pickTabs
	open func(to int)
}

func (s *tabStrip) MouseHandler() func(tview.MouseAction, *tcell.EventMouse, func(tview.Primitive)) (bool, tview.Primitive) {
	return func(action tview.MouseAction, ev *tcell.EventMouse, _ func(tview.Primitive)) (bool, tview.Primitive) {
		x, y := ev.Position()
		if !s.InRect(x, y) {
			return false, nil
		}
		if action == tview.MouseLeftClick {
			rx, _, _, _ := s.GetInnerRect()
			if to := s.tabs.under(x - rx); to >= 0 && to != s.tabs.at {
				s.open(to)
			}
		}
		return true, nil
	}
}

// to is the section a key goes to, or -1: Tab and Shift-Tab round them, a
// digit straight to one.
func (t *pickTabs) to(ev *tcell.EventKey) int {
	n := len(t.names)
	switch ev.Key() {
	case tcell.KeyTab:
		return (t.at + 1) % n
	case tcell.KeyBacktab:
		return (t.at + n - 1) % n
	case tcell.KeyRune:
		if r := ev.Rune(); r >= '1' && r <= '9' && int(r-'1') < n {
			return int(r - '1')
		}
	}
	return -1
}

// tabbedRows are the rows a picker is sized for: its own, or as many as
// the tallest of its sections.
func tabbedRows(items []pickItem, tabs *pickTabs) int {
	if tabs != nil {
		return max(visibleItems(items), tabs.rows)
	}
	return visibleItems(items)
}

// can reports whether a key can be done with an item.
func (k pickKey) can(it pickItem) bool { return k.when == nil || k.when(it) }

func (a *App) showPickerWith(title string, items []pickItem, opts pickerOptions, onSelect func(pickItem)) *livePicker {
	// Esc goes back to the picker this one was opened from (back.go).
	if claimed := a.claimBack(title); opts.back == nil {
		opts.back = claimed
	}
	start, onNew, onDelete := opts.start, opts.onNew, opts.onDelete
	opts.keys = a.boundPickKeys(opts.scope, opts.keys)
	if opts.scope != "" {
		if a.offered == nil {
			a.offered = map[string][]pickKey{}
		}
		a.offered[opts.scope] = opts.keys
	}
	if opts.embed != nil {
		keys := make([]pickKey, len(opts.keys))
		for i, k := range opts.keys {
			k.keys = opts.embed.keyless(k.keys)
			keys[i] = k
		}
		opts.keys = keys
	}
	list := tview.NewList().ShowSecondaryText(false)
	list.SetHighlightFullLine(true)
	list.SetMainTextColor(colText)
	list.SetSelectedStyle(styleSelected)

	input := filterField(tview.NewInputField())

	footer := tview.NewTextView().SetDynamicColors(true)

	shown := make([]pickItem, 0, len(items))
	// shownAt is each shown item's place among items, which marks go by.
	var shownAt []int
	marks := opts.marks
	if marks != nil {
		marks.items = items
	}
	// rebuilding is set while the list is filled again, whose every item
	// added moves the cursor on the way to where it ends.
	rebuilding := false
	rebuild := func(query string) {
		rebuilding = true
		defer func() { rebuilding = false }()
		list.Clear()
		shown, shownAt = shown[:0], shownAt[:0]
		// What an item is called comes before what its explanation says:
		// searching for a worktree finds the action named so before one that
		// mentions a worktree in passing. Before both, an item every typed
		// word starts a word of, or an alias: "cc split" is Claude Code in a
		// split, whatever else the letters run through. Among those the
		// name with the fewest words left unsaid comes first, then the
		// preferred, then the list's own order.
		type hit struct {
			it    pickItem
			at    int
			tier  int
			score int
			rest  int
		}
		typed := strings.TrimSpace(query) != ""
		var hits []hit
		for n, it := range items {
			if it.Hidden && !typed {
				continue
			}
			if it.Rule {
				if !typed {
					hits = append(hits, hit{it: it, at: n})
				}
				continue
			}
			score, ok := fuzzy.Match(query, searchable(it.Label+" "+it.Sub)+" "+strings.Join(it.Aliases, " "))
			tier := 1
			if !ok && it.About != "" {
				score, ok = fuzzy.Match(query, it.About)
				tier = 2
			}
			rest := 0
			if typed {
				if all, left := wordsMatch(query, it); all {
					ok, tier, rest = true, 0, left
				}
			}
			if !ok {
				continue
			}
			hits = append(hits, hit{it, n, tier, score, rest})
		}
		if typed {
			sort.SliceStable(hits, func(i, j int) bool {
				l, r := hits[i], hits[j]
				switch {
				case l.tier != r.tier:
					return l.tier < r.tier
				case l.tier == 0 && l.rest != r.rest:
					return l.rest < r.rest
				case l.tier == 0 && l.it.Prefer != r.it.Prefer:
					return l.it.Prefer < r.it.Prefer
				case l.tier == 0:
					return false
				case l.score != r.score:
					return l.score > r.score
				}
				return l.it.Prefer < r.it.Prefer
			})
		}
		for _, h := range hits {
			label := h.it.Label
			if h.it.Sub != "" && !h.it.Rule {
				colour := colDim
				if h.it.SubRole != "" {
					colour = role(h.it.SubRole)
				}
				label += "   " + tag(colour) + h.it.Sub + tagEnd
			}
			shown, shownAt = append(shown, h.it), append(shownAt, h.at)
			list.AddItem(label, "", 0, nil)
		}
	}
	rebuild(opts.query)
	if opts.query != "" && start >= 0 && start < len(items) {
		// start is an item's place among all of them; the filter has left
		// fewer.
		want, at := items[start].Label, 0
		for i, it := range shown {
			if it.Label == want {
				at = i
			}
		}
		start = at
	}
	if start > 0 && start < list.GetItemCount() {
		list.SetCurrentItem(start)
	}
	// isRule tells a line between sections, which is never under the
	// cursor; offRule is the nearest item from i, onward in the direction
	// the cursor went, or back when there is none that way.
	isRule := func(i int) bool { return i >= 0 && i < len(shown) && shown[i].Rule }
	offRule := func(i, dir int) int {
		if dir == 0 {
			dir = 1
		}
		for _, d := range []int{dir, -dir} {
			for j := i + d; j >= 0 && j < len(shown); j += d {
				if !isRule(j) {
					return j
				}
			}
		}
		return i
	}
	// pass takes the cursor on past a rule it came to going dir; settle
	// off one it was left on when the list was filled again. tview tells
	// of a move before it makes it, so the cursor cannot be put right
	// while it is told.
	pass := func(dir int) {
		if i := list.GetCurrentItem(); isRule(i) {
			list.SetCurrentItem(offRule(i, dir))
		}
	}
	settle := func() { pass(1) }
	settle()
	if opts.query != "" {
		input.SetText(opts.query)
	}
	// What Esc does in a picker that opened on its filter depends on
	// whether anything is typed, and the hint follows it (filterHint).
	var typed func()
	// moved hears where the cursor came to, once it has settled.
	moved := func(int) {}
	input.SetChangedFunc(func(query string) {
		rebuild(query)
		settle()
		moved(list.GetCurrentItem())
		if typed != nil {
			typed()
		}
		if opts.searched != nil {
			opts.searched(query)
		}
	})

	pageName := opts.page
	if pageName == "" {
		pageName = pagePicker
	}
	// embedScreen is a screen's actions beneath the picker's keys: a key the
	// picker answers is not offered for something else.
	var embedScreen func() (string, []uiAction)
	if opts.embed != nil {
		pageName = opts.embed.page
		embedScreen = func() (string, []uiAction) {
			title, acts := opts.embed.screen()
			taken := []uiAction{{keys: "Enter"}, {keys: "/"}, {keys: "j"}, {keys: "k"}, {keys: "g"}, {keys: "G"}}
			for _, k := range opts.keys {
				taken = append(taken, uiAction{keys: k.keys})
				for _, more := range k.also {
					taken = append(taken, uiAction{keys: more})
				}
			}
			if onNew != nil {
				taken = append(taken, uiAction{keys: "n"})
			}
			if onDelete != nil {
				taken = append(taken, uiAction{keys: "d"})
			}
			if marks != nil {
				taken = append(taken, uiAction{keys: "space"})
			}
			return title, keysFreeOf(acts, taken)
		}
	}
	dismiss := func() {
		if opts.embed == nil {
			a.closeModal(pageName)
		}
	}
	// giveUp closes the picker with nothing chosen; a screen is not given up.
	giveUp := func() {
		if opts.embed != nil {
			return
		}
		dismiss()
		if opts.cancel != nil {
			opts.cancel()
		}
	}
	// leave notes how to open the picker again as it is, as it closes to
	// run what was chosen: what that opens comes back here when cancelled.
	leave := func() {
		// An action picker only launches what was picked: what that opens
		// goes back where the picker was opened from, not to it.
		if opts.filter {
			return
		}
		at := start
		if i := list.GetCurrentItem(); i >= 0 && i < len(shownAt) {
			at = shownAt[i]
		}
		query := input.GetText()
		a.leaveReturn(title, func() {
			again := opts
			again.start, again.query, again.onList = at, query, true
			a.showPickerWith(title, items, again, onSelect)
		}, opts.back)
	}
	choose := func() {
		i := list.GetCurrentItem()
		if i < 0 || i >= len(shown) || onSelect == nil || isRule(i) {
			return
		}
		if marks.count() > 0 && !opts.enterMarked {
			a.flash(oneItemOnly(opts.enterName))
			return
		}
		it := shown[i]
		leave()
		dismiss()
		onSelect(it)
	}

	filtering := false
	// retitle draws the title, with how many are marked.
	var retitle func()
	normalHint := func() string {
		// Only what can be done: moving, filtering and closing are what
		// every list does, and are not said.
		var hints []string
		if marks.count() > 0 {
			// What can be done with the marked, and how to stop marking.
			for _, k := range opts.keys {
				if k.marked && k.keys != "" && k.hint != "" {
					hints = append(hints, k.keys+" "+k.hint)
				}
			}
			hints = append(hints, "space mark", "Esc unmark")
			return " " + tag(colMuted) + "NORMAL" + tagEnd + "   " + litHint(strings.Join(hints, " · "))
		}
		switch {
		case onSelect == nil:
		case opts.enterHint != "":
			hints = append(hints, "Enter "+opts.enterHint)
		case opts.again != 0:
			hints = append(hints, fmt.Sprintf("Enter or %c select", opts.again))
		default:
			hints = append(hints, "Enter select")
		}
		if marks != nil {
			hints = append(hints, "space mark")
		}
		for _, k := range opts.keys {
			// A key-less action is the actions picker's alone, and one with
			// no hint is looked for there: its key works, unnamed.
			if k.keys != "" && k.hint != "" && !k.markedOnly {
				hints = append(hints, k.keys+" "+k.hint)
			}
		}
		if onNew != nil {
			hints = append(hints, "n new")
		}
		if onDelete != nil {
			hints = append(hints, "d delete")
		}
		hint := ""
		if len(hints) > 0 {
			hint = "   " + litHint(strings.Join(hints, " · "))
		}
		return " " + tag(colMuted) + "NORMAL" + tagEnd + hint
	}
	filterHint := func() {
		enter := "Enter select"
		if opts.enterHint != "" && onSelect != nil {
			enter = "Enter " + opts.enterHint
		}
		footer.SetText(" " + tag(colWarn) + "FILTER" + tagEnd + "   " + litHint(enter))
	}
	if opts.filter {
		typed = func() {
			if filtering {
				filterHint()
			}
		}
	}
	setMode := func(filter bool) {
		filtering = filter
		if filtering {
			filterHint()
			a.tv.SetFocus(input)
			return
		}
		footer.SetText(normalHint())
		a.tv.SetFocus(list)
	}
	// A click on the list or into the filter goes there as the keys would,
	// footer and all.
	list.SetFocusFunc(func() {
		if filtering {
			setMode(false)
		}
	})
	input.SetFocusFunc(func() {
		if !filtering {
			setMode(true)
		}
	})

	move := func(delta int) {
		if n := list.GetItemCount(); n > 0 {
			next := list.GetCurrentItem() + delta
			list.SetCurrentItem(max(0, min(next, n-1)))
			pass(delta)
		}
	}
	// arrow moves the cursor for an arrow or a page key, past a rule; the
	// list's own handler would not know to step over one.
	arrow := func(ev *tcell.EventKey) bool {
		_, _, _, page := list.GetInnerRect()
		switch ev.Key() {
		case tcell.KeyUp:
			move(-1)
		case tcell.KeyDown:
			move(1)
		case tcell.KeyPgUp:
			move(-max(page, 1))
		case tcell.KeyPgDn:
			move(max(page, 1))
		case tcell.KeyHome:
			list.SetCurrentItem(0)
			pass(1)
		case tcell.KeyEnd:
			list.SetCurrentItem(list.GetItemCount() - 1)
			pass(-1)
		default:
			return false
		}
		return true
	}

	input.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
		switch ev.Key() {
		case tcell.KeyEsc:
			// A picker that opened on its filter closes on Esc while nothing
			// is typed: there is no list it was taken from to go back to.
			if opts.filter && !opts.walked && input.GetText() == "" {
				giveUp()
				if opts.back != nil {
					opts.back()
				}
				return nil
			}
			setMode(false)
			return nil
		case tcell.KeyEnter:
			choose()
			return nil
		case tcell.KeyUp, tcell.KeyDown, tcell.KeyPgUp, tcell.KeyPgDn:
			arrow(ev)
			return nil
		case tcell.KeyCtrlN:
			move(1)
			return nil
		case tcell.KeyCtrlP:
			move(-1)
			return nil
		}
		return ev
	})

	list.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
		// What can be done with the item under the cursor, as a list of
		// actions, the way every list of the main screens has it.
		if a.opensSelectionActions(ev) {
			i := list.GetCurrentItem()
			if i < 0 || i >= len(shown) || isRule(i) {
				a.flash("nothing is selected")
				return nil
			}
			it := shown[i]
			var acts []uiAction
			marking := marks.count() > 0
			if onSelect != nil && opts.enterName != "" && !marking {
				acts = append(acts, uiAction{name: opts.enterName, about: opts.enterAbout, keys: "Enter", rank: 1, run: func() {
					leave()
					dismiss()
					onSelect(it)
				}})
			}
			for n, k := range opts.keys {
				name, about := k.name, k.about
				if k.named != nil {
					name, about = k.named()
				}
				if name == "" || !k.can(it) || marking && !k.marked {
					continue
				}
				acts = append(acts, uiAction{name: name, about: about, keys: k.keys, also: k.also, rank: 10 + n, run: func() {
					if !k.stay {
						leave()
						dismiss()
					}
					k.run(it)
				}})
			}
			if len(acts) == 0 {
				a.flash("nothing can be done with it")
				return nil
			}
			a.showActions(tview.Escape(plainText(it.Label)), acts)
			return nil
		}
		if opts.tabs != nil {
			if to := opts.tabs.to(ev); to >= 0 {
				if to != opts.tabs.at {
					dismiss()
					opts.tabs.open(to)
				}
				return nil
			}
		}
		for _, k := range opts.keys {
			if keysMatch(k.keys, k.also, ev) {
				if marks.count() > 0 && !k.marked {
					a.flash(oneItemOnly(k.name))
					return nil
				}
				it, on := pickItem{}, false
				if i := list.GetCurrentItem(); i >= 0 && i < len(shown) && !isRule(i) {
					it, on = shown[i], true
				}
				if on || k.empty {
					if !k.stay {
						leave()
						dismiss()
					}
					k.run(it)
				}
				return nil
			}
		}
		if arrow(ev) {
			return nil
		}
		switch ev.Key() {
		case tcell.KeyEsc:
			// Marks go first, the picker with the next Esc.
			if marks.count() > 0 {
				marks.at = nil
				retitle()
				return nil
			}
			// A screen is not closed, so its filter goes the way a
			// dialog's goes with it: Esc after Esc, the filter cleared.
			if opts.embed != nil {
				if input.GetText() != "" {
					input.SetText("")
				}
				return nil
			}
			giveUp()
			if opts.back != nil {
				opts.back()
			}
			return nil
		case tcell.KeyEnter:
			choose()
			return nil
		case tcell.KeyRune:
			if ev.Rune() == ' ' && marks != nil {
				if i := list.GetCurrentItem(); i >= 0 && i < len(shown) && !isRule(i) {
					marks.toggle(shownAt[i])
					retitle()
					move(1)
				}
				return nil
			}
			if opts.again != 0 && ev.Rune() == opts.again {
				choose()
				return nil
			}
			switch ev.Rune() {
			case '/':
				setMode(true)
				return nil
			case 'j':
				move(1)
				return nil
			case 'k':
				move(-1)
				return nil
			case 'g':
				list.SetCurrentItem(0)
				pass(1)
				return nil
			case 'G':
				list.SetCurrentItem(list.GetItemCount() - 1)
				pass(-1)
				return nil
			case 'q':
				if opts.embed != nil {
					break
				}
				giveUp()
				if opts.back != nil {
					opts.back()
				}
				return nil
			case 'n':
				if onNew != nil {
					leave()
					dismiss()
					onNew()
				}
				return nil
			case 'd':
				if onDelete != nil {
					if i := list.GetCurrentItem(); i >= 0 && i < len(shown) {
						it := shown[i]
						leave()
						dismiss()
						onDelete(it)
					}
				}
				return nil
			}
			// Runes are shortcuts in tview's List; nothing here uses them.
			// A screen's own keys come after the picker's.
			if opts.embed != nil {
				a.actionKeys(ev, opts.scope, nil, embedScreen)
			}
			return nil
		}
		if opts.embed != nil && a.actionKeys(ev, opts.scope, nil, embedScreen) {
			return nil
		}
		return ev
	})

	flex := tview.NewFlex().SetDirection(tview.FlexRow)
	strip := ""
	if opts.tabs != nil {
		strip = opts.tabs.strip()
		// The strip and a blank line under it, so the sections read as
		// tabs and not as the list's first row.
		tabs := opts.tabs
		flex.AddItem(&tabStrip{TextView: tview.NewTextView().SetDynamicColors(true).SetWrap(false).SetText(strip), tabs: tabs,
			open: func(to int) { dismiss(); tabs.open(to) }}, 1, 0, false).
			AddItem(tview.NewTextView(), 1, 0, false)
	}
	flex.AddItem(input, 1, 0, false)
	header := tview.NewTextView().SetDynamicColors(true).SetWrap(false)
	// A section without columns still keeps their line, for the same size.
	if opts.header != "" || opts.tabs != nil {
		header.SetText(opts.header)
		flex.AddItem(header, 1, 0, false)
	}
	view := &bandedList{List: list, banded: func(row int) bool {
		return marks != nil && row < len(shownAt) && marks.at[shownAt[row]]
	}, item: func(row int) (pickItem, bool) {
		if row < 0 || row >= len(shown) {
			return pickItem{}, false
		}
		return shown[row], true
	}}
	flex.AddItem(view, 0, 1, true)

	// The width a packed picker needs: its longest row, its title, and room
	// for every explanation to fit in explainLines.
	inner := 0
	for _, it := range items {
		if it.Rule {
			continue
		}
		row := it.Label
		if it.Sub != "" {
			row += "   " + it.Sub
		}
		inner = max(inner, tview.TaggedStringWidth(row)+1)
	}
	inner = max(inner, tview.TaggedStringWidth(title)+4, tview.TaggedStringWidth(opts.header)+1, tview.TaggedStringWidth(strip)+1, 40)
	if opts.explain {
		for _, it := range items {
			for inner < 76 && len(tview.WordWrap(it.About, inner)) > explainLines {
				inner += 2
			}
		}
	}
	inner = min(inner, 76)

	extra := 0
	if opts.header != "" || opts.tabs != nil {
		extra = 1
	}
	if opts.tabs != nil {
		extra += 2
	}
	explain := func(int) {}
	if opts.explain {
		about := tview.NewTextView().SetWrap(true).SetWordWrap(true).SetTextColor(colMuted)
		explain = func(i int) {
			if i >= 0 && i < len(shown) {
				// A plain About may hold brackets that are no colours.
				about.SetDynamicColors(shown[i].AboutMarkup != "")
				if shown[i].AboutMarkup != "" {
					about.SetText(shown[i].AboutMarkup)
					return
				}
				about.SetText(shown[i].About)
				return
			}
			about.SetText("")
		}
		input.SetChangedFunc(func(query string) {
			rebuild(query)
			settle()
			explain(list.GetCurrentItem())
			moved(list.GetCurrentItem())
			if typed != nil {
				typed()
			}
			if opts.searched != nil {
				opts.searched(query)
			}
		})
		explain(list.GetCurrentItem())
		lines := 1
		for _, it := range items {
			lines = max(lines, len(tview.WordWrap(it.About, inner)))
		}
		lines = min(lines, explainLines)
		if opts.tabs != nil {
			lines = explainLines
		}
		// A rule above the explanation and one below it, so it reads as a
		// pane of its own and not as the start of the key hints.
		flex.AddItem(rule(), 1, 0, false).AddItem(about, lines, 0, false).AddItem(rule(), 1, 0, false)
		extra += 2 + lines
	}
	if opts.preview != nil {
		tried := ""
		if i := list.GetCurrentItem(); i >= 0 && i < len(shown) {
			tried = shown[i].Label
		}
		moved = func(i int) {
			if i < 0 || i >= len(shown) || shown[i].Label == tried {
				return
			}
			tried = shown[i].Label
			opts.preview(shown[i], input.GetText())
		}
	}
	list.SetChangedFunc(func(i int, _, _ string, _ rune) {
		// The cursor goes on past a rule (pass), and is heard there.
		if isRule(i) {
			return
		}
		explain(i)
		if !rebuilding {
			moved(i)
		}
	})
	flex.AddItem(footer, 1, 0, false)
	retitle = func() {
		// The hint follows the marks: what can be done changes with them.
		if !filtering {
			footer.SetText(normalHint())
		}
		if n := marks.count(); n > 0 {
			box(flex.Box, fmt.Sprintf("%s · %d marked", title, n))
			return
		}
		box(flex.Box, title)
	}
	retitle()
	if opts.bright {
		for _, b := range []interface{ SetBackgroundColor(tcell.Color) *tview.Box }{flex, list, footer, input} {
			b.SetBackgroundColor(colPicker)
		}
		input.SetFieldBackgroundColor(colPicker)
		input.SetLabelStyle(tcell.StyleDefault.Foreground(colAccent).Background(colPicker))
		list.SetMainTextStyle(tcell.StyleDefault.Foreground(colText).Background(colPicker))
	}

	pad := 0
	if opts.pack || opts.explain {
		pad = 1
	}
	fitFooterPadded(flex, footer, 1, pad)
	frame := &pickerFrame{Flex: flex, target: func() tview.Primitive {
		if filtering {
			return input
		}
		return list
	}, settle: settle}
	if opts.relabel != nil {
		frame.resized = func(width int) {
			opts.relabel(items, width)
			at := list.GetCurrentItem()
			rebuild(input.GetText())
			if at >= 0 && at < list.GetItemCount() {
				list.SetCurrentItem(at)
			}
			settle()
		}
	}
	var page tview.Primitive
	if opts.embed != nil {
		page = frame
	} else if opts.pack {
		footerLines := len(tview.WordWrap(normalHint(), inner))
		page = modalFixed(frame, inner+2+2*pad, 2+1+tabbedRows(items, opts.tabs)+extra+footerLines)
	} else if opts.wide {
		// As wide as its longest row and as tall as its rows, up to most of
		// the screen: a log of two commits is not a screenful of nothing
		// with the commits in a corner. A list whose rows follow the width
		// is laid out at the widest first, to see what it would take.
		page = modalFit(frame, func(w, h int) (int, int) {
			most := w * widePct / 100
			if opts.relabel != nil {
				opts.relabel(items, most-4)
			}
			rows := 0
			for _, it := range items {
				// A rule is as wide as what is there.
				if it.Rule {
					continue
				}
				row := it.Label
				if it.Sub != "" {
					row += "   " + it.Sub
				}
				rows = max(rows, tview.TaggedStringWidth(row)+1)
			}
			// inner is the width the explanations were measured at, so the
			// pane under the list is as tall as they need.
			rows = max(rows, tview.TaggedStringWidth(title)+4, tview.TaggedStringWidth(header.GetText(false))+1, tview.TaggedStringWidth(strip)+1, inner)
			if opts.tabs != nil {
				rows = max(rows, opts.tabs.width+1)
			}
			width := min(most, rows+2+2*pad)
			footerLines := len(tview.WordWrap(normalHint(), width-2-2*pad))
			return width, min(h*85/100, 2+1+tabbedRows(items, opts.tabs)+extra+footerLines)
		})
	} else {
		page = modalPct(frame, 70, 70)
	}
	if opts.bright {
		if box, ok := page.(*modalBox); ok {
			box.bright = true
		}
	}
	if opts.embed != nil {
		// A screen stays under every dialog, whenever it is read again, and
		// takes the keys only when it is in front with nothing over it.
		shown := opts.embed.shown()
		a.pages.AddPage(pageName, page, true, shown)
		a.pages.SendToBack(pageName)
		focused := a.tv.GetFocus()
		setMode(!opts.onList && opts.query != "")
		if !shown || a.modalOpen() {
			a.tv.SetFocus(focused)
		}
	} else {
		a.pages.AddPage(pageName, page, true, true)
		setMode(!opts.onList && (opts.filter || opts.query != ""))
	}

	same := opts.same
	if same == nil {
		same = func(a, b pickItem) bool { return a.Label == b.Label }
	}
	return &livePicker{
		open: func() bool { return a.pages.GetPage(pageName) == page },
		current: func() (pickItem, bool) {
			if i := list.GetCurrentItem(); i >= 0 && i < len(shown) && !isRule(i) {
				return shown[i], true
			}
			return pickItem{}, false
		},
		set: func(retitled string, next []pickItem) {
			title = retitled
			var current *pickItem
			if i := list.GetCurrentItem(); i >= 0 && i < len(shown) {
				it := shown[i]
				current = &it
			}
			at := list.GetCurrentItem()
			items = next
			if marks != nil {
				marks.items = items
			}
			rebuild(input.GetText())
			// While typing, the cursor is on the best match, whatever came
			// in above what was best before.
			switch {
			case filtering:
				at = 0
			case current != nil:
				for i, it := range shown {
					if same(it, *current) {
						at = i
						break
					}
				}
			}
			if at >= 0 && at < list.GetItemCount() {
				list.SetCurrentItem(at)
			}
			settle()
			explain(list.GetCurrentItem())
			retitle()
		},
		setHeader: func(text string) { header.SetText(text) },
	}
}

// searchable is a row as a filter reads it: the text drawn, not the colour
// tags around it, whose letters would match what nobody sees. Read once a
// row, since a filter reads every row at every key.
func searchable(markup string) string {
	if !strings.Contains(markup, "[") {
		return markup
	}
	searchableMu.Lock()
	defer searchableMu.Unlock()
	if plain, ok := searchableCache[markup]; ok {
		return plain
	}
	if len(searchableCache) > 4096 {
		searchableCache = map[string]string{}
	}
	plain := plainText(markup)
	searchableCache[markup] = plain
	return plain
}

var (
	searchableMu    sync.Mutex
	searchableCache = map[string]string{}
)

// oneItemOnly says why an action is not done while items are marked.
func oneItemOnly(name string) string {
	if name == "" {
		return "that works on one item - Esc takes the marks off first"
	}
	return name + " works on one item - Esc takes the marks off first"
}

// visibleItems counts the items listed before anything is typed; a picker
// is as tall as they need, and those found by typing scroll.
func visibleItems(items []pickItem) int {
	n := 0
	for _, it := range items {
		if !it.Hidden {
			n++
		}
	}
	return max(n, 1)
}

// rule is a line across a dialog, setting a pane apart from what is above.
func rule() tview.Primitive {
	line := tview.NewBox()
	line.SetDrawFunc(func(screen tcell.Screen, x, y, w, h int) (int, int, int, int) {
		for col := x; col < x+w; col++ {
			screen.SetContent(col, y, tview.Borders.Horizontal, nil, baseStyle().Foreground(colDim))
		}
		return x, y, w, h
	})
	return line
}

// pickerFrame hands focus to whichever half of the picker its mode is in. A
// Flex would give it to the item it was built with, and focus comes back that
// way whenever a modal above closes - a task that opened the picker closes its
// own page after it - which left a list in NORMAL mode typing into its filter.
type pickerFrame struct {
	*tview.Flex
	target func() tview.Primitive
	// resized hears the width of a row whenever it changes.
	resized func(width int)
	width   int
	// settle takes the cursor off a rule a click left it on.
	settle func()
}

func (f *pickerFrame) Draw(screen tcell.Screen) {
	if f.settle != nil {
		f.settle()
	}
	if f.resized != nil {
		_, _, w, _ := f.GetRect()
		if row := w - 4; row != f.width {
			f.width = row
			f.resized(row)
		}
	}
	f.Flex.Draw(screen)
}

func (f *pickerFrame) Focus(delegate func(p tview.Primitive)) { delegate(f.target()) }

// ------------------------------------------------------------- formatting

// humanAge renders a timestamp as a coarse relative age.
func humanAge(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	case d < 365*24*time.Hour:
		return fmt.Sprintf("%dmo ago", int(d.Hours()/24/30))
	default:
		return fmt.Sprintf("%dy ago", int(d.Hours()/24/365))
	}
}

// buttonKeyOf is the key of a button whose name would otherwise light a
// letter nobody would guess - "Commit and Push" is pressed by its push, not
// by the m its own letters come to. The same name has the same key in every
// dialog.
var buttonKeyOf = map[string]rune{
	"Cancel":                'c',
	"Commit and Push":       'p',
	"Commit and Force Push": 'f',
}

// Reserve c for Cancel even when an earlier action also starts with c.
func buttonKeys(labels []string) []rune {
	keys := make([]rune, len(labels))
	used := map[rune]bool{}
	for i, label := range labels {
		if key, ok := buttonKeyOf[label]; ok && !used[key] {
			keys[i] = key
			used[key] = true
		}
	}
	// The keys a form moves and starts typing with are no button's.
	for _, key := range navigationKeys {
		used[key] = true
	}
	for i, label := range labels {
		if keys[i] != 0 {
			continue
		}
		for _, key := range strings.ToLower(label) + "1234567890" {
			if !used[key] && (unicode.IsLetter(key) || unicode.IsDigit(key)) {
				keys[i] = key
				used[key] = true
				break
			}
		}
	}
	return keys
}

// formButtonLabels are the buttons' names, without the marked letters.
func formButtonLabels(form *tview.Form) []string {
	labels := make([]string, form.GetButtonCount())
	for i := range labels {
		labels[i] = buttonName(form.GetButton(i).GetLabel())
	}
	return labels
}

// formButtonHint says which mode the form is in and what the keys do there.
// A button is pressed by the letter lit in its label and by nothing else, so
// the hint names exactly those letters; while typing, Esc comes first.
func (a *App) formButtonHint(form *tview.Form) string {
	labels := formButtonLabels(form)
	keys := buttonKeys(labels)
	insert := false
	if mode := a.formModes[form]; mode != nil {
		insert = mode.insert
	}
	buttons := make([]string, 0, len(labels))
	var direct []string
	for i, label := range labels {
		buttons = append(buttons, fmt.Sprintf("%c %s", keys[i], strings.ToLower(label)))
		if label == "Send" {
			direct = append(direct, "Ctrl-S send")
		}
	}
	if insert {
		hints := append(direct, "Esc stop typing, then "+strings.Join(buttons, " · "))
		return strings.Join(hints, " · ")
	}
	return strings.Join(append(append(buttons, direct...), "i type"), " · ")
}

// A modal leaves one empty line beneath its buttons. Draw there after its
// internal frame, which would otherwise erase the hint.
type confirmationHint struct {
	*tview.Modal
	hint string
}

func (m *confirmationHint) Draw(screen tcell.Screen) {
	m.Modal.Draw(screen)
	x, y, w, h := m.GetRect()
	tview.Print(screen, litHint(m.hint), x+2, y+h-2, max(0, w-4), tview.AlignCenter, colDim)
}

// Forms keep their hints outside the scrollable fields and button row.
func (a *App) hintForm(form *tview.Form) {
	hintPanel(form.Box, func() string { return a.formButtonHint(form) }, 1, 1, 2, 2)
}

// litHint writes a hint - "Enter open · x stop · z log in front" - with
// each key in the keys' colour and what it does in the quiet one, so the
// keys are found at a glance. Every hint goes through it; a part that does
// not start with a key - a state, a note - stays quiet whole.
func litHint(text string) string {
	parts := strings.Split(text, "·")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, litHintPart(part))
		}
	}
	return strings.Join(out, tag(colDim)+" · "+tagEnd)
}

// litHintPart is one part of a hint: its key lit, and the key after a
// ", then " - "Esc stop typing, then s save" - lit too.
func litHintPart(part string) string {
	before, after, then := strings.Cut(part, ", then ")
	key, rest, _ := strings.Cut(before, " ")
	lit := tag(colDim) + esc(before) + tagEnd
	if hintKey(key) {
		lit = tag(role("hint.key")) + esc(key) + tagEnd
		if rest = strings.TrimSpace(rest); rest != "" {
			lit += " " + tag(colDim) + esc(rest) + tagEnd
		}
	}
	if then {
		lit += tag(colDim) + ", then " + tagEnd + litHintPart(after)
	}
	return lit
}

// hintKey reports whether a hint's word is a key: a letter or a sign, a
// named key, or one held with Ctrl, Alt or Shift.
func hintKey(word string) bool {
	switch {
	case len([]rune(word)) == 1:
		return true
	case strings.HasPrefix(word, "Ctrl-"), strings.HasPrefix(word, "Alt-"), strings.HasPrefix(word, "Shift-"):
		return true
	}
	switch word {
	case "Enter", "Esc", "Tab", "Space", "Backspace", "Del", "PgUp", "PgDn":
		return true
	}
	return false
}

// Reserve space inside the border so scrolling content cannot overwrite hints.
func hintPanel(panel *tview.Box, hint func() string, top, bottom, left, right int) {
	panel.SetDrawFunc(func(screen tcell.Screen, x, y, w, h int) (int, int, int, int) {
		width := max(0, w-2-left-right)
		lines := tview.WordWrap(hint(), max(1, width))
		for i, line := range lines {
			tview.Print(screen, litHint(line), x+1+left, y+h-1-len(lines)+i, width, tview.AlignLeft, colDim)
		}
		return x + 1 + left, y + 1 + top, width, max(0, h-2-top-bottom-len(lines))
	})
}

// Hints wrap with their block instead of disappearing off the terminal edge.
func fitFooter(block *tview.Flex, footer *tview.TextView, inset int) {
	fitFooterPadded(block, footer, inset, 0)
}

// fitFooterPadded is fitFooter with pad more columns on either side.
func fitFooterPadded(block *tview.Flex, footer *tview.TextView, inset, pad int) {
	block.SetDrawFunc(func(screen tcell.Screen, x, y, w, h int) (int, int, int, int) {
		side := inset + pad
		// The padding is the block's own, in its background; what is under
		// the modal must not show through it.
		style := tcell.StyleDefault.Background(block.GetBackgroundColor())
		for row := y + inset; row < y+h-inset; row++ {
			for i := range pad {
				screen.SetContent(x+inset+i, row, ' ', nil, style)
				screen.SetContent(x+w-1-inset-i, row, ' ', nil, style)
			}
		}
		width := max(1, w-2*side)
		lines := len(tview.WordWrap(footer.GetText(false), width))
		block.ResizeItem(footer, max(1, lines), 0)
		return x + side, y + inset, max(0, w-2*side), max(0, h-2*inset)
	})
}

// halfPage moves a reader by half its height on Ctrl-D and Ctrl-U, as vim
// does, and reports whether the key was one of them. Whole pages are tview's
// own: Ctrl-F and Ctrl-B, PgDn and PgUp.
func halfPage(view *tview.TextView, ev *tcell.EventKey) bool {
	_, _, _, height := view.GetInnerRect()
	step := max(1, height/2)
	row, col := view.GetScrollOffset()
	switch ev.Key() {
	case tcell.KeyCtrlD:
		// tview keeps the last page in view if this goes past the end.
		view.ScrollTo(row+step, col)
	case tcell.KeyCtrlU:
		view.ScrollTo(max(0, row-step), col)
	default:
		return false
	}
	return true
}

// plainText is markup as it reads on screen, without its tags, for a title.
func plainText(markup string) string {
	return strings.Join(strings.Fields(tview.NewTextView().SetDynamicColors(true).SetText(markup).GetText(true)), " ")
}

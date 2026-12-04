package ui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// pane is a table with a fuzzy filter line on top and a detail column that
// slides in on the right.
//
// It has two modes, like vim: in NORMAL mode single letters are commands, in
// FILTER mode (entered with "/") typing narrows the list while the arrow keys
// and Enter still drive the table.
type pane struct {
	app   *App
	root  *tview.Flex
	body  *tview.Flex
	table *tview.Table
	// kept draws the stretches of the selected row that keep their colours.
	kept *keptTable
	// stackBelow is the body width below which the detail column goes under
	// the list rather than beside it.
	stackBelow int
	filter     *tview.InputField
	header     *tview.TextView
	headerRow  *statusLine
	helpHint   *tview.TextView
	detail     *tview.TextView
	// fitDetail lays the detail out to the width it is drawn at, for content
	// that is drawn as boxes; nil goes back to plain text.
	fitDetail func(render func(width int) string)

	filtering bool
	// marks are the rows picked with space for a command that takes several,
	// by data index. A list that offers it sets markable; its rows draw the
	// marks themselves.
	markable      bool
	marks         map[int]bool
	width         int    // inner width of the table, for column layout
	bodyDirection int    // current tview.Flex direction of body, so we only set it on change
	lastQuery     string // the query the rows were last drawn for
	// chosen says the person has put the cursor somewhere - a key in the
	// list, a click, a row picked for them - since it last went to the
	// top. Until then it stays on the first row: what loads at start
	// puts the list in order again, and the cursor following the row it
	// started on scrolled the rows above it out of sight.
	chosen        bool
	detailSeq     int // guards against a stale async detail arriving late
	detailShown   bool
	detailFocused bool
	query         string

	onQuery  func(string)              // rebuild rows for a new query
	onDetail func(idx int, focus bool) // fill the detail column for a row
	onOpen   func(ask bool)            // the Open and Open With… actions: clone/update and open the editor, or ask which first
	// scope is the section of keybinds.toml the list's actions are bound in.
	scope string
	// selection and screen are what can be done with the row under the
	// cursor (or the marked rows) and with the list itself: they answer the
	// keys and fill the two action pickers (palette.go). selection says nil
	// when there is no row.
	selection func() (string, []uiAction)
	screen    func() (string, []uiAction)
	headline  func() string // header text
	reload    func()        // rebuild rows from the current data
	// listWeight and detailWeight share the body between the list and
	// the detail, 1 and 1 unless a screen says otherwise.
	listWeight, detailWeight int
	// focusElsewhere, when set, names a panel of the screen beside the
	// pane's own that has the focus, for the focus to come back to after
	// a dialog; nil when it is the list's or the detail's. focused hears
	// the pane take the focus into its list or detail. onSelect hears the
	// cursor move.
	focusElsewhere func() tview.Primitive
	focused        func(tview.Primitive)
	onSelect       func()
	// extraKeys, when set, hears the keys of the list and the detail
	// first: a screen with more panels than the pane's.
	extraKeys func(*tcell.EventKey) bool

	// detailFor is the data index the detail column currently shows, and
	// debounce delays following the cursor so holding j does not fire a
	// request per row.
	detailFor int
	debounce  *time.Timer
	debounceN int
}

// detailDebounce is how long the selection has to settle before the detail
// column follows it.
const detailDebounce = 300 * time.Millisecond

// narrowBodyWidth is the body width below which the detail column stacks
// under the list instead of sitting beside it: side by side needs enough
// room for both the table's columns and readable detail prose. A list with
// wider rows sets its own (pane.stackBelow).
const narrowBodyWidth = 100

func (a *App) newPane(title, scope string) *pane {
	p := &pane{app: a, scope: scope, detailFor: -1, bodyDirection: tview.FlexColumn, stackBelow: narrowBodyWidth, listWeight: 1, detailWeight: 1}

	p.header = tview.NewTextView().SetDynamicColors(true)
	p.helpHint = tview.NewTextView().SetDynamicColors(true).SetText(litHint("? help")).SetTextAlign(tview.AlignRight)
	p.headerRow = newStatusLine(p.header, p.helpHint)

	p.filter = filterField(tview.NewInputField())
	p.filter.SetChangedFunc(func(text string) {
		p.query = text
		if p.onQuery != nil {
			p.onQuery(text)
		}
	})

	p.table = tview.NewTable().
		SetSelectable(true, false).
		SetFixed(1, 0).
		SetSeparator(' ')
	p.table.SetSelectedStyle(styleSelected)
	box(p.table.Box, title)
	// Track the usable width so the rows can be laid out to fit. The handler
	// is given the outer rect and has to return the content rect, which for a
	// bordered box without padding is one cell in on every side.
	p.table.SetDrawFunc(func(_ tcell.Screen, x, y, w, h int) (int, int, int, int) {
		if inner := w - 2; inner != p.width {
			p.width = inner
			go p.app.tv.QueueUpdateDraw(func() {
				if p.reload != nil {
					p.reload()
				}
			})
		}
		return x + 1, y + 1, w - 2, h - 2
	})

	p.detail = tview.NewTextView().
		SetDynamicColors(true).
		SetScrollable(true).
		SetWrap(true).
		SetWordWrap(true)
	p.detail.SetTextColor(colText)
	box(p.detail.Box, "Details").SetBorderPadding(0, 0, 1, 1)
	p.fitDetail = a.widthAware(p.detail)

	p.kept = newKeptTable(p.table, 1)
	p.body = tview.NewFlex().AddItem(p.kept, 0, 1, true)
	// Stack the list and the detail column vertically once the body is too
	// narrow for both to be readable side by side.
	p.body.SetDrawFunc(func(_ tcell.Screen, x, y, w, h int) (int, int, int, int) {
		direction := tview.FlexColumn
		if w < p.stackBelow {
			direction = tview.FlexRow
		}
		if direction != p.bodyDirection {
			p.bodyDirection = direction
			p.body.SetDirection(direction)
		}
		return x, y, w, h
	})

	p.root = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(p.filter, 1, 0, false).
		AddItem(p.body, 0, 1, true).
		AddItem(p.headerRow, 1, 0, false)
	p.headerRow.holdIn(p.root)

	p.filter.SetInputCapture(p.filterKeys)
	p.table.SetInputCapture(p.tableKeys)
	p.detail.SetInputCapture(p.detailKeys)
	p.table.SetSelectedFunc(func(int, int) { p.enter() })
	p.table.SetSelectionChangedFunc(func(int, int) {
		p.revealHeadings()
		if p.onSelect != nil {
			p.onSelect()
		}
		p.followSelection()
	})
	return p
}

// revealHeadings keeps the headings right above the cursor on screen. tview
// scrolls only as far as the selected row itself, so the cursor on the first
// row of a group left the group's heading hidden under the column header.
func (p *pane) revealHeadings() {
	row, _ := p.table.GetSelection()
	top := row
	for top > 1 {
		cell := p.table.GetCell(top-1, 0)
		if cell == nil || !cell.NotSelectable {
			break
		}
		top--
	}
	// Row 0 is the fixed column header; the first row below it is 1+offset.
	if offset, column := p.table.GetOffset(); top-1 < offset {
		p.table.SetOffset(top-1, column)
	}
}

// enter loads the detail column for the selected row and moves into it.
func (p *pane) enter() {
	i := p.selectedIndex()
	if i < 0 || p.onDetail == nil {
		return
	}
	p.stopDebounce()
	p.detailFor = i
	p.onDetail(i, true)
}

// followSelection keeps an open detail column in step with the cursor. It does
// nothing while the column is closed, and waits for the cursor to settle so
// that scrolling through a list does not fire a request per row.
func (p *pane) followSelection() {
	if !p.detailShown || p.onDetail == nil {
		return
	}
	if i := p.selectedIndex(); i < 0 || i == p.detailFor {
		return
	}
	p.stopDebounce()
	p.debounceN++
	seq := p.debounceN
	p.debounce = time.AfterFunc(detailDebounce, func() {
		p.app.tv.QueueUpdateDraw(func() {
			// A newer move, a closed column or an Enter in the meantime wins.
			if seq != p.debounceN || !p.detailShown {
				return
			}
			i := p.selectedIndex()
			if i < 0 || i == p.detailFor {
				return
			}
			p.detailFor = i
			p.onDetail(i, false)
		})
	})
}

func (p *pane) stopDebounce() {
	p.debounceN++
	if p.debounce != nil {
		p.debounce.Stop()
		p.debounce = nil
	}
}

// focusTarget is the primitive that should receive focus when the tab is shown.
func (p *pane) focusTarget() tview.Primitive {
	if p.focusElsewhere != nil {
		if other := p.focusElsewhere(); other != nil {
			return other
		}
	}
	if p.detailShown && p.detailFocused {
		return p.detail
	}
	if p.filtering {
		return p.filter
	}
	return p.table
}

// ------------------------------------------------------------------ focus

func (p *pane) focusTable() {
	p.filtering = false
	p.detailFocused = false
	focusBox(p.table.Box, true)
	focusBox(p.detail.Box, false)
	p.app.tv.SetFocus(p.table)
	if p.focused != nil {
		p.focused(p.table)
	}
	p.updateHeader()
}

func (p *pane) focusDetail() {
	if !p.detailShown {
		return
	}
	p.filtering = false
	p.detailFocused = true
	focusBox(p.table.Box, false)
	focusBox(p.detail.Box, true)
	p.app.tv.SetFocus(p.detail)
	if p.focused != nil {
		p.focused(p.detail)
	}
	p.updateHeader()
}

func (p *pane) startFilter() {
	p.filtering = true
	p.app.tv.SetFocus(p.filter)
	p.updateHeader()
}

func (p *pane) clearFilter() {
	p.filter.SetText("")
	p.query = ""
	p.focusTable()
}

// ----------------------------------------------------------- detail column

// openDetail reveals the right hand column, taking the focus only when asked:
// following the cursor must leave the focus in the list.
func (p *pane) openDetail(title, text string, focus bool) {
	if focus || !p.detailShown {
		p.showDetail(title, text)
		if !focus {
			p.focusTable()
		}
		return
	}
	p.setDetail(title, text)
}

// showDetail reveals the right hand column and moves focus into it.
func (p *pane) showDetail(title, text string) {
	p.app.stopTextWait(p.detail)
	if !p.detailShown {
		p.body.AddItem(p.detail, 0, p.detailWeight, false)
		p.detailShown = true
	}
	p.detail.SetTitle(" " + title + " ")
	p.fitDetail(nil)
	p.detail.SetText(text)
	p.detail.ScrollToBeginning()
	p.focusDetail()
}

// setDetail replaces the text without touching focus, for async updates.
func (p *pane) setDetail(title, text string) {
	p.app.stopTextWait(p.detail)
	if !p.detailShown {
		return
	}
	p.detail.SetTitle(" " + title + " ")
	p.fitDetail(nil)
	p.detail.SetText(text)
	p.detail.ScrollToBeginning()
}

// setDetailFunc is setDetail for content that has to be laid out to a width:
// render is called with the width the column is drawn at, and again when that
// changes.
func (p *pane) setDetailFunc(title string, render func(width int) string) {
	p.app.stopTextWait(p.detail)
	if !p.detailShown {
		return
	}
	p.detail.SetTitle(" " + title + " ")
	p.fitDetail(render)
	p.detail.ScrollToBeginning()
}

func (p *pane) hideDetail() {
	p.app.stopTextWait(p.detail)
	if !p.detailShown {
		return
	}
	p.stopDebounce()
	p.detailFor = -1
	p.body.RemoveItem(p.detail)
	p.detailShown = false
	p.focusTable()
}

// ------------------------------------------------------------------ header

func (p *pane) updateHeader() {
	text := ""
	if p.headline != nil {
		text = p.headline()
	}
	mode := tag(colMuted) + "NORMAL" + tagEnd
	switch {
	case p.filtering:
		mode = tag(colWarn) + "FILTER" + tagEnd
	case p.detailFocused:
		mode = tag(colAccent) + "DETAIL" + tagEnd
	case len(p.marks) > 0:
		mode = tag(colAccent) + fmt.Sprintf("SELECT %d", len(p.marks)) + tagEnd
	}
	p.headerRow.setRight(p.app.rightLine())
	p.header.SetText(" " + mode + "  " + text)
}

// ------------------------------------------------------------------- keys

// filterKeys forwards navigation keys to the table while typing.
func (p *pane) filterKeys(ev *tcell.EventKey) *tcell.EventKey {
	switch ev.Key() {
	case tcell.KeyEsc:
		// Leave filter mode but keep the narrowed list, so the commands can
		// act on what was just filtered. A second Esc clears the query.
		p.focusTable()
		return nil
	case tcell.KeyEnter:
		p.focusTable()
		p.enter()
		return nil
	case tcell.KeyUp, tcell.KeyDown, tcell.KeyPgUp, tcell.KeyPgDn, tcell.KeyHome, tcell.KeyEnd:
		p.forwardToTable(ev)
		return nil
	case tcell.KeyCtrlN:
		p.forwardToTable(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone))
		return nil
	case tcell.KeyCtrlP:
		p.forwardToTable(tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModNone))
		return nil
	}
	if p.openWhileFiltering(ev) {
		return nil
	}
	return ev
}

// openWhileFiltering opens what the filter found on the keys of Open and
// Open With…, as bound; every other key is the filter's, and so is any
// plain character, whatever the user bound it to.
func (p *pane) openWhileFiltering(ev *tcell.EventKey) bool {
	if p.selection == nil || ev.Key() == tcell.KeyRune && ev.Modifiers()&(tcell.ModAlt|tcell.ModCtrl) == 0 {
		return false
	}
	_, acts := p.selection()
	acts = p.app.bound(p.scope, acts)
	for _, act := range acts {
		if id := act.ident(); (id == "open" || id == "open_with") && act.matches(ev) {
			act.run()
			return true
		}
	}
	return false
}

func (p *pane) forwardToTable(ev *tcell.EventKey) {
	selectionInTable(p.table)
	if handler := p.table.InputHandler(); handler != nil {
		handler(ev, func(tview.Primitive) {})
	}
}

// selectionInTable puts a table's cursor back inside it when it is not.
// tview looks for a cell to select from the cursor onwards and stops only
// when it comes round to where it set out: in a table with nothing to
// select - Activity with every watch stopped - a cursor left on a row or a
// column that is gone is never come back to, and a key that moves it spins
// for ever with the event loop. Every key goes through here first.
func selectionInTable(p tview.Primitive) {
	t, ok := p.(interface {
		GetSelection() (int, int)
		GetRowCount() int
		GetColumnCount() int
		Select(row, column int) *tview.Table
	})
	if !ok {
		return
	}
	rows, columns := t.GetRowCount(), t.GetColumnCount()
	if rows == 0 || columns == 0 {
		return
	}
	row, column := t.GetSelection()
	if row >= 0 && row < rows && column >= 0 && column < columns {
		return
	}
	t.Select(min(max(row, 0), rows-1), min(max(column, 0), columns-1))
}

// altKeys handles Alt with a letter: an action's key, or swallowed, so it
// cannot act as the plain letter - Alt-o must never reorder the list.
func (p *pane) altKeys(ev *tcell.EventKey) bool {
	if ev.Key() != tcell.KeyRune || ev.Modifiers()&tcell.ModAlt == 0 {
		return false
	}
	p.actionKeys(ev)
	return true
}

// actionKeys answers the action pickers' keys and the actions' own.
func (p *pane) actionKeys(ev *tcell.EventKey) bool {
	return p.app.actionKeys(ev, p.scope, p.selection, p.screen)
}

// tableKeys implements NORMAL mode.
func (p *pane) tableKeys(ev *tcell.EventKey) *tcell.EventKey {
	p.chosen = true
	if p.extraKeys != nil && p.extraKeys(ev) {
		return nil
	}
	if p.app.opensPicker(ev) && p.actionKeys(ev) {
		return nil
	}
	if p.altKeys(ev) {
		return nil
	}
	switch ev.Key() {
	case tcell.KeyEsc:
		switch {
		case p.query != "":
			p.clearFilter()
			if p.onQuery != nil {
				p.onQuery("")
			}
		case len(p.marks) > 0:
			p.clearMarks()
		case p.detailShown:
			p.hideDetail()
		}
		return nil
	case tcell.KeyRight:
		if p.detailShown {
			p.focusDetail()
			return nil
		}
	case tcell.KeyRune:
		switch ev.Rune() {
		case '/':
			p.startFilter()
			return nil
		case 'q':
			p.app.tv.Stop()
			return nil
		case '?':
			p.app.showHelp()
			return nil
		case ' ':
			if p.markable {
				p.toggleMark()
				return nil
			}
		case 'j':
			p.forwardToTable(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone))
			return nil
		case 'k':
			p.forwardToTable(tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModNone))
			return nil
		case 'l':
			if p.detailShown {
				p.focusDetail()
				return nil
			}
		case 'g':
			p.table.Select(1, 0)
			return nil
		case 'G':
			p.table.Select(p.table.GetRowCount()-1, 0)
			return nil
		}
		if p.app.tabKey(ev.Rune()) {
			return nil
		}
	}
	if p.actionKeys(ev) {
		return nil
	}
	return ev
}

// detailKeys handles the right hand column. Scrolling itself (j/k/g/G/Ctrl-F/
// Ctrl-B/arrows) is already implemented by tview's TextView.
func (p *pane) detailKeys(ev *tcell.EventKey) *tcell.EventKey {
	if p.extraKeys != nil && p.extraKeys(ev) {
		return nil
	}
	if p.app.opensPicker(ev) && p.actionKeys(ev) {
		return nil
	}
	if p.altKeys(ev) {
		return nil
	}
	switch ev.Key() {
	case tcell.KeyEsc, tcell.KeyLeft:
		p.focusTable()
		return nil
	case tcell.KeyRune:
		switch ev.Rune() {
		case 'h':
			p.focusTable()
			return nil
		case 'q':
			p.app.tv.Stop()
			return nil
		case '?':
			p.app.showHelp()
			return nil
		case '/':
			p.startFilter()
			return nil
		}
		if p.app.tabKey(ev.Rune()) {
			return nil
		}
	}
	// The row commands work while reading the detail too.
	if p.actionKeys(ev) {
		return nil
	}
	return ev
}

// selectRow puts the cursor back where it was after the rows were rebuilt.
//
// A redraw happens for all sorts of reasons - a resize, the detail column
// opening beside the table, a refresh - and none of them should move the
// cursor. A new filter should, though: there the best match is what you want
// to land on.
func (p *pane) selectRow(previous, first int) {
	if first <= 0 {
		p.lastQuery = p.query
		return
	}
	target, kept := first, false
	isItem := func(row int) bool {
		cell := p.table.GetCell(row, 0)
		if cell == nil {
			return false
		}
		_, ok := cell.GetReference().(int)
		return ok
	}
	if previous >= 0 && p.query == p.lastQuery && !p.chosen {
		// Nobody has moved yet: the top of the list, whatever is on it.
		p.lastQuery = p.query
		_, column := p.table.GetOffset()
		p.table.SetOffset(0, column)
		p.table.Select(first, 0)
		return
	}
	if previous >= 0 && p.query == p.lastQuery {
		for row := 1; row < p.table.GetRowCount(); row++ {
			cell := p.table.GetCell(row, 0)
			if cell == nil {
				continue
			}
			if i, ok := cell.GetReference().(int); ok && i == previous {
				target, kept = row, true
				break
			}
		}
		// The row went - hidden, filtered away - while the query stayed:
		// the cursor takes the row that took its place, the next one, so a
		// list being sorted through goes on from there; the last row's
		// place is the one before it.
		if !kept {
			at, _ := p.table.GetSelection()
			for row := max(at, 1); row < p.table.GetRowCount() && !kept; row++ {
				if isItem(row) {
					target, kept = row, true
				}
			}
			for row := min(at, p.table.GetRowCount()-1); row >= 1 && !kept; row-- {
				if isItem(row) {
					target, kept = row, true
				}
			}
		}
	}
	p.lastQuery = p.query
	_, column := p.table.GetOffset()
	if !kept {
		// A new filter, or a cleared one, starts at the top: the cursor on
		// the first row and the view with it.
		p.table.SetOffset(0, column)
		p.table.Select(target, 0)
		return
	}
	// The selected row keeps its line on screen, wherever the refilled table
	// puts it. Left alone, tview keeps following the end of a list that once
	// fitted, and a list that grew - under headings, say - scrolled away from
	// the cursor.
	row, _ := p.table.GetSelection()
	offset, _ := p.table.GetOffset()
	line := max(row-offset, 1)
	if _, _, _, height := p.table.GetInnerRect(); height > 1 {
		line = min(line, height-1)
	}
	p.table.SetOffset(max(target-line, 0), column)
	p.table.Select(target, 0)
}

// toTop puts the cursor on the first row, for a list read anew from the
// servers: its rows are not the rows the cursor was among, and keeping its
// place in them landed on another merge request. An open detail stays open
// and follows; the focus leaves it for the list, so what is being read is
// not changed under the reader.
func (p *pane) toTop() {
	if p.detailFocused {
		p.detailFocused = false
		focusBox(p.detail.Box, false)
		focusBox(p.table.Box, true)
		if p.detail.HasFocus() {
			p.app.tv.SetFocus(p.table)
		}
		p.updateHeader()
	}
	p.chosen = false
	for row := 1; row < p.table.GetRowCount(); row++ {
		if _, ok := p.table.GetCell(row, 0).GetReference().(int); ok {
			_, column := p.table.GetOffset()
			p.table.SetOffset(0, column)
			p.table.Select(row, 0)
			return
		}
	}
}

// toggleMark marks the row under the cursor, or unmarks it, and moves on to the
// next one, so that a run of rows is picked by holding space.
func (p *pane) toggleMark() {
	i := p.selectedIndex()
	if i < 0 {
		return
	}
	if p.marks[i] {
		delete(p.marks, i)
	} else {
		if p.marks == nil {
			p.marks = map[int]bool{}
		}
		p.marks[i] = true
	}
	p.forwardToTable(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone))
	if p.reload != nil {
		p.reload()
	}
	p.updateHeader()
}

// clearMarks forgets every marked row; the data they point into changed, or
// the command that took them is done.
func (p *pane) clearMarks() {
	if len(p.marks) == 0 {
		return
	}
	p.marks = nil
	if p.reload != nil {
		p.reload()
	}
	p.updateHeader()
}

// marked is the data indexes of the marked rows, in order.
func (p *pane) marked() []int {
	out := make([]int, 0, len(p.marks))
	for i := range p.marks {
		out = append(out, i)
	}
	sort.Ints(out)
	return out
}

// selectWhere puts the cursor on the first row whose data index matches. A row
// the filter hides stays unselected.
func (p *pane) selectWhere(match func(i int) bool) {
	for row := 1; row < p.table.GetRowCount(); row++ {
		if i, ok := p.table.GetCell(row, 0).GetReference().(int); ok && match(i) {
			p.chosen = true
			p.table.Select(row, 0)
			return
		}
	}
}

// selectedIndex maps the highlighted table row onto the underlying data slice.
// It returns -1 when the list is empty.
func (p *pane) selectedIndex() int {
	row, _ := p.table.GetSelection()
	if row < 1 || row >= p.table.GetRowCount() {
		return -1
	}
	ref := p.table.GetCell(row, 0).GetReference()
	if i, ok := ref.(int); ok {
		return i
	}
	return -1
}

// setHeaders writes the table's header row. A trailing filler column makes the
// selection band span the whole row instead of stopping after the last word.
func (p *pane) setHeaders(titles ...string) {
	for c, t := range titles {
		cell := tview.NewTableCell(t).
			SetTextColor(colDim).
			SetSelectable(false)
		p.table.SetCell(0, c, cell)
	}
	p.table.SetCell(0, len(titles), tview.NewTableCell("").SetSelectable(false).SetExpansion(1))
}

// fill adds the trailing filler cell to a data row.
func (p *pane) fill(row, column int) {
	p.table.SetCell(row, column, tview.NewTableCell("").SetExpansion(1))
}

// contentWidth is the width available for the rows, once the border is gone.
func (p *pane) contentWidth() int {
	if p.width > 0 {
		return p.width
	}
	return 80
}

// trunc shortens s to at most n cells, marking the cut with an ellipsis.
func trunc(s string, n int) string {
	if n <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	if n == 1 {
		return "…"
	}
	return string(r[:n-1]) + "…"
}

// paneTab is one tab of a pane's title: its name, its key, whether it is
// the one shown, and the news counted after it while it is not.
type paneTab struct {
	name, key string
	on        bool
	news      int
}

// paneTabs is a pane's title when it has tabs - Repositories and
// Changes, Tasks and Repos: the one shown lit as a panel's title is, the
// rest quieter, each with its key - a letter: [ and ] go between them
// too, as elsewhere, but are not hinted. What is new behind a tab not
// shown is counted after it, as Activity's news is after its tab.
func paneTabs(tabs []paneTab) string {
	var parts []string
	for _, t := range tabs {
		if t.on {
			parts = append(parts, strings.TrimSpace(panelTitle(t.name, t.key)))
			continue
		}
		part := tag(colMuted) + esc(t.name+" ["+t.key+"]") + tagEnd
		if t.news > 0 {
			part += " " + tag(role("tabs.new")) + "[::b]" + esc(fmt.Sprintf("%s%d", glyphDot, t.news)) + "[::-]" + tagEnd
		}
		parts = append(parts, part)
	}
	return " " + strings.Join(parts, " "+tag(colMuted)+glyphTabSeparator+tagEnd+" ") + " "
}

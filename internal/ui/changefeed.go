package ui

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/rivo/tview"

	"github.com/tobola/unagit/internal/changefeed"
	"github.com/tobola/unagit/internal/editors"
	"github.com/tobola/unagit/internal/forge"
	"github.com/tobola/unagit/internal/fuzzy"
	"github.com/tobola/unagit/internal/gitx"
)

// Changes is the second tab of Repositories: what changed lately in every
// working copy on disk - each clone, its worktrees, a merge request's
// branch - newest first, so what agents did while nobody looked is seen
// in one place. A row is a commit, or what a copy has not committed yet.
// It is read from a cache (internal/changefeed) and kept current behind
// the interface, a quiet look at every copy every few seconds and a read
// of only those that moved; nothing spins and nothing is asked. What came
// since the tab was last looked at is set apart, as on Activity, and
// counted after the Repositories tab from every screen.

// feedEvery is how often every copy is looked at: two quiet gits apiece.
const feedEvery = 10 * time.Second

// feedReaders is how many copies are looked at side by side.
const feedReaders = 4

// feedState is the Changes tab's: the cache, the rows shown, and when it
// was looked at.
type feedState struct {
	cache  changefeed.Feed
	loaded bool
	// on says Repositories shows Changes in place of the repositories.
	on      bool
	rows    []feedRow
	reading bool
	// since is the last visit before this one, which the rows are set
	// apart by; left when the tab was last left, which the count after
	// Repositories goes by while it is not in front.
	since, left time.Time
	// detail is what was read for the row the detail shows, by its key.
	detail map[string]string
}

// feedRow is one row: a commit of a copy, or (commit nil) what the copy
// has not committed.
type feedRow struct {
	st     changefeed.State
	commit *changefeed.Commit
}

func (r feedRow) key() string {
	if r.commit != nil {
		return r.st.Dir + " " + r.commit.SHA
	}
	return r.st.Dir + " work"
}

// seen is when unagit first saw what the row says.
func (r feedRow) seen() time.Time {
	if r.commit != nil {
		return r.commit.Seen
	}
	return r.st.Changed
}

// at is when it happened, as far as git or the disk tells.
func (r feedRow) at() time.Time {
	if r.commit != nil {
		return r.commit.At
	}
	if !r.st.Edited.IsZero() {
		return r.st.Edited
	}
	return r.st.Changed
}

// where is the copy as a row names it: its branch, and what it is when it
// is not the clone.
func (r feedRow) where() string {
	branch := firstOf(r.st.Branch, "detached")
	switch {
	case r.st.Where == "worktree":
		return "wt " + branch
	case strings.HasPrefix(r.st.Where, "!"):
		return r.st.Where + " " + branch
	}
	return branch
}

// loadFeed reads the cache the first time it is wanted.
func (a *App) loadFeed() *feedState {
	f := &a.feed
	if !f.loaded {
		f.cache, f.loaded = changefeed.Load(a.cfg.IndexPath("changes")), true
		f.detail = map[string]string{}
	}
	return f
}

// workingCopies are the copies the tab follows: every clone of the list
// that is not hidden, its merge requests' branch worktrees and the plain
// worktrees, each once. A review's worktree holds a merge request that is
// not the user's work, and is left out.
func (a *App) workingCopies() []changefeed.Copy {
	seen := map[string]bool{}
	var out []changefeed.Copy
	add := func(c changefeed.Copy) {
		c.Dir = filepath.Clean(c.Dir)
		if c.Dir == "." || seen[c.Dir] || a.cfg.Filters.IsHidden(c.Instance, c.Path) {
			return
		}
		seen[c.Dir] = true
		out = append(out, c)
	}
	for _, pr := range a.projects {
		info := a.disk[projectKey{pr.Instance, pr.PathWithNamespace}]
		if !info.Cloned {
			continue
		}
		add(changefeed.Copy{Instance: pr.Instance, Path: pr.PathWithNamespace, Dir: a.projectDir(pr.Instance, pr.PathWithNamespace), Where: "clone"})
		iids := make([]int, 0, len(info.MRs))
		for iid := range info.MRs {
			iids = append(iids, iid)
		}
		sort.Ints(iids)
		for _, iid := range iids {
			if m := info.MRs[iid]; m.Branch && m.BranchDir != "" {
				add(changefeed.Copy{Instance: pr.Instance, Path: pr.PathWithNamespace, Dir: m.BranchDir, Where: fmt.Sprintf("!%d", iid)})
			}
		}
	}
	for _, w := range a.worktrees {
		members := []worktreeRow{w}
		if w.grouped() {
			members = w.Members
		}
		for _, m := range members {
			if m.keptReview() || m.Dir == "" {
				continue
			}
			add(changefeed.Copy{Instance: m.Instance, Path: m.Path, Dir: m.Dir, Where: "worktree"})
		}
	}
	return out
}

// watchFeed looks at every copy while unagit runs, the first time as soon
// as the disk was read.
func (a *App) watchFeed(stop <-chan struct{}) {
	every := a.feedEvery
	if every == 0 {
		every = feedEvery
	}
	tick := time.NewTicker(every)
	defer tick.Stop()
	first := time.After(time.Second)
	for {
		select {
		case <-stop:
			return
		case <-first:
		case <-tick.C:
		}
		a.tv.QueueUpdate(func() { a.readFeed(nil) })
	}
}

// readFeed looks at every copy, off the event loop, reads again those that
// moved, and puts what changed in place; then, when set, runs on the loop.
// It runs on the loop; a look under way is not started twice.
func (a *App) readFeed(then func()) {
	f := a.loadFeed()
	if f.reading || a.vault == nil || len(a.projects) == 0 {
		return
	}
	copies := a.workingCopies()
	prev := make(map[string]changefeed.State, len(f.cache.Copies))
	for dir, st := range f.cache.Copies {
		prev[dir] = st
	}
	f.reading = true
	go func() {
		g := gitx.New("", nil)
		now := time.Now()
		type result struct {
			st changefeed.State
			ok bool
		}
		results := make([]result, len(copies))
		var wg sync.WaitGroup
		turns := make(chan struct{}, feedReaders)
		for i, c := range copies {
			wg.Add(1)
			turns <- struct{}{}
			go func() {
				defer wg.Done()
				defer func() { <-turns }()
				look, err := changefeed.Print(g, c.Dir)
				if err != nil {
					return
				}
				old, had := prev[c.Dir]
				if had && old.Refs == look.Refs && old.Work == look.Work && old.Copy == c {
					results[i] = result{old, true}
					return
				}
				st, err := changefeed.Read(g, c, look, old, had, now)
				if err == nil {
					results[i] = result{st, true}
				}
			}()
		}
		wg.Wait()
		next := make(map[string]changefeed.State, len(copies))
		changed := len(prev) != len(copies)
		for i, c := range copies {
			r := results[i]
			if !r.ok {
				// Not readable now - a worktree being made, a lock held:
				// what was known of it stays.
				if old, had := prev[c.Dir]; had {
					next[c.Dir] = old
				}
				continue
			}
			next[c.Dir] = r.st
			if old, had := prev[c.Dir]; !had || old.Read != r.st.Read {
				changed = true
			}
		}
		a.tv.QueueUpdateDraw(func() {
			f.reading = false
			if changed {
				f.cache.Copies = next
				if err := changefeed.Save(a.cfg.IndexPath("changes"), f.cache); err != nil {
					a.errorf("cannot keep the changes: %v", err)
				}
				f.detail = map[string]string{}
				if f.on {
					a.projectsPane.reload()
				} else {
					a.projectsPane.table.SetTitle(a.projectsTitle())
				}
			}
			if then != nil {
				then()
			}
		})
	}()
}

// feedRows are the rows of the tab, newest first: every copy's commits -
// a commit two copies have, the clone's - and what each has not committed.
func (a *App) feedRows(query string) []feedRow {
	f := a.loadFeed()
	copies := make([]changefeed.State, 0, len(f.cache.Copies))
	for _, st := range f.cache.Copies {
		if a.cfg.Filters.IsHidden(st.Instance, st.Path) || !a.cfg.Filters.MatchesServer(st.Instance) {
			continue
		}
		copies = append(copies, st)
	}
	// The clone first, so a commit its worktrees share is the clone's.
	sort.SliceStable(copies, func(i, j int) bool {
		ci, cj := copies[i].Where == "clone", copies[j].Where == "clone"
		if ci != cj {
			return ci
		}
		return copies[i].Dir < copies[j].Dir
	})
	seen := map[string]bool{}
	var rows []feedRow
	for _, st := range copies {
		if st.Files > 0 {
			rows = append(rows, feedRow{st: st})
		}
		for i := range st.Commits {
			c := &st.Commits[i]
			key := st.Instance + " " + st.Path + " " + c.SHA
			if seen[key] {
				continue
			}
			seen[key] = true
			rows = append(rows, feedRow{st: st, commit: c})
		}
	}
	if q := strings.TrimSpace(query); q != "" {
		kept := rows[:0]
		for _, r := range rows {
			hay := r.st.Path + " " + r.where() + " " + r.st.Dir
			if r.commit != nil {
				hay += " " + r.commit.Subject + " " + r.commit.Author + " " + r.commit.SHA
			} else {
				hay += " not committed"
			}
			if _, ok := fuzzy.Match(q, hay); ok {
				kept = append(kept, r)
			}
		}
		rows = kept
	}
	sort.SliceStable(rows, func(i, j int) bool {
		si, sj := rows[i].seen(), rows[j].seen()
		if !si.Equal(sj) {
			return si.After(sj)
		}
		return rows[i].at().After(rows[j].at())
	})
	return rows
}

// projectsTitle is the title of Repositories: its two tabs, with what is
// new in Changes counted after it while the list is shown.
func (a *App) projectsTitle() string {
	return paneTabs([]paneTab{{name: "Repositories", key: "1", on: !a.feed.on}, {name: "Changes", key: "N", on: a.feed.on, news: a.feedNews()}})
}

// feedNews counts what came since Changes was last looked at, for the
// count after it; nothing while it is shown.
func (a *App) feedNews() int {
	f := a.loadFeed()
	if f.on {
		return 0
	}
	since := a.cfg.State.ChangesVisit
	if f.left.After(since) {
		since = f.left
	}
	if since.IsZero() {
		// Never looked at: what is there is not news, it is the start.
		return 0
	}
	n := 0
	for _, r := range a.feedRows("") {
		if r.seen().After(since) {
			n++
		}
	}
	return n
}

// visitFeed is the tab coming to the front: what came since the last
// visit is set apart for this one, and the visit noted for the next.
func (a *App) visitFeed() {
	f := a.loadFeed()
	f.since = a.cfg.State.ChangesVisit
	a.cfg.State.ChangesVisit = time.Now()
	a.saveState()
	a.readFeed(nil)
}

// leaveFeed is the tab going from the front.
func (a *App) leaveFeed() { a.loadFeed().left = time.Now() }

// showFeed puts Changes in Repositories in place of the list, or the list
// back.
func (a *App) showFeed(on bool) {
	f := a.loadFeed()
	p := a.projectsPane
	if a.currentTab() != pageProjects {
		a.switchTab(pageProjects)
	}
	if f.on != on {
		if f.on {
			a.leaveFeed()
		}
		f.on = on
		p.markable = !on
		p.marks = map[int]bool{}
		p.table.Select(0, 0)
		p.chosen = false
		if on {
			a.visitFeed()
		}
		if p.detailShown {
			p.hideDetail()
		}
		p.reload()
	}
	p.focusTable()
}

// feedAt is the row at a data index.
func (a *App) feedAt(i int) (feedRow, bool) {
	f := a.loadFeed()
	if i < 0 || i >= len(f.rows) {
		return feedRow{}, false
	}
	return f.rows[i], true
}

// drawFeed fills the pane with the rows of Changes.
func (a *App) drawFeed(p *pane) {
	f := a.loadFeed()
	previous := p.selectedIndex()
	p.table.Clear()
	p.kept.reset()
	f.rows = a.feedRows(p.query)
	var whens, repos, wheres, whats, bys []int
	for _, r := range f.rows {
		whens = append(whens, cells(humanAge(r.at())))
		repos = append(repos, cells(r.st.Path))
		wheres = append(wheres, cells(r.where()))
		whats = append(whats, cells(feedWhat(r))+2)
		bys = append(bys, cells(feedBy(r)))
	}
	whenCol := flexColumn("WHEN", whens, 4, 0.5)
	repoCol := flexColumn("REPOSITORY", repos, 10, 1.5)
	whereCol := flexColumn("WHERE", wheres, 8, 1)
	whatCol := flexColumn("WHAT", whats, 16, 4)
	byCol := flexColumn("BY", bys, 6, 1)
	whereCol.drop, byCol.drop = 2, 1
	spare := layoutColumns(p.contentWidth()-1, fixedColumn(1), whenCol, repoCol, whereCol, whatCol, byCol)
	whatCol.width += max(0, spare)
	heading := role("column.header")
	head := []field{{width: 1},
		{text: "WHEN", width: whenCol.width, colour: heading},
		{text: "REPOSITORY", width: repoCol.width, colour: heading},
		{text: "WHERE", width: whereCol.width, colour: heading},
		{text: "WHAT", width: whatCol.width, colour: heading},
		{text: "BY", width: byCol.width, colour: heading}}
	p.table.SetCell(0, 0, tview.NewTableCell(rowText(withHeadingIcons(head))).SetSelectable(false).SetExpansion(1))
	row := 1
	parted := false
	for i, r := range f.rows {
		isNew := !f.since.IsZero() && r.seen().After(f.since)
		if !isNew && !parted && i > 0 && !f.since.IsZero() {
			// What came since the last visit stands above the line.
			p.table.SetCell(row, 0, tview.NewTableCell(a.feedVisitLine(p.contentWidth())).SetSelectable(false).SetExpansion(1))
			row++
		}
		if !isNew {
			parted = true
		}
		mark := field{width: 1}
		if isNew {
			mark = field{text: glyphNew, width: 1, colour: role("changes.new")}
		}
		what := field{text: feedWhat(r), width: whatCol.width, colour: role("changes.subject")}
		if r.commit == nil {
			what.colour = role("changes.work")
		} else if r.commit.Unpushed {
			what = field{raw: tag(role("changes.unpushed")) + glyphAhead + tagEnd + " " + tag(role("changes.subject")) + esc(truncCells(r.commit.Subject, whatCol.width-2)) + tagEnd, width: whatCol.width}
		}
		fields := []field{mark,
			{text: humanAge(r.at()), width: whenCol.width, colour: role("column.age")},
			{text: r.st.Path, width: repoCol.width, colour: role("changes.repository"), shorten: shortenRepo},
			{text: r.where(), width: whereCol.width, colour: role("column.branch"), shorten: shortenBranch},
			what,
			{text: feedBy(r), width: byCol.width, colour: role("column.author")}}
		p.table.SetCell(row, 0, tview.NewTableCell(rowText(fields)).SetReference(i).SetExpansion(1))
		row++
	}
	if len(f.rows) == 0 {
		empty := "Nothing changed lately in your clones and worktrees - commits and what is not committed come here as they happen."
		if p.query != "" {
			empty = "No change matches."
		}
		p.table.SetCell(1, 0, tview.NewTableCell(" "+tag(colMuted)+esc(empty)+tagEnd).SetSelectable(false).SetExpansion(1))
		return
	}
	p.selectRow(previous, 1)
}

// feedWhat is a row's few words: the commit's subject, or how much is not
// committed.
func feedWhat(r feedRow) string {
	if r.commit != nil {
		return r.commit.Subject
	}
	return fmt.Sprintf("%d %s not committed%s", r.st.Files, plural(r.st.Files, "file", "files"), lineWords(r.st.Added, r.st.Deleted))
}

// feedBy is who made a commit, and how much it changed.
func feedBy(r feedRow) string {
	if r.commit == nil {
		return ""
	}
	return r.commit.Author
}

// lineWords is " +12 −3", a side with none left out.
func lineWords(added, deleted int) string {
	out := ""
	if added > 0 {
		out += fmt.Sprintf(" +%d", added)
	}
	if deleted > 0 {
		out += fmt.Sprintf(" −%d", deleted)
	}
	return out
}

// truncCells cuts a text to a width, with an ellipsis.
func truncCells(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if cells(s) <= width {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && cells(string(r))+1 > width {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}

// feedVisitLine sets apart what came since the last visit, as Activity's
// log does.
func (a *App) feedVisitLine(width int) string {
	label := " since your last visit · " + eventTime(a.loadFeed().since) + " "
	left := 2
	right := max(0, width-left-cells(label))
	return tag(role("activity.visit")) + strings.Repeat(glyphBar, left) + "[::b]" + esc(label) + "[::-]" + strings.Repeat(glyphBar, right) + tagEnd
}

// feedHeadline is the pane's header over Changes.
func (a *App) feedHeadline() string {
	f := a.loadFeed()
	commits, work, fresh := 0, 0, 0
	for _, r := range f.rows {
		if r.commit != nil {
			commits++
		} else {
			work++
		}
		if !f.since.IsZero() && r.seen().After(f.since) {
			fresh++
		}
	}
	parts := []string{}
	if fresh > 0 {
		parts = append(parts, tag(role("changes.new"))+fmt.Sprintf("%s %d new", glyphNew, fresh)+tagEnd)
	}
	words := []string{counted(commits, "commit", "commits")}
	if work > 0 {
		words = append(words, counted(work, "copy with work not committed", "copies with work not committed"))
	}
	words = append(words, "across "+counted(len(f.cache.Copies), "clone or worktree", "clones and worktrees"))
	parts = append(parts, tag(colMuted)+strings.Join(words, " · ")+tagEnd)
	return strings.Join(parts, tag(colMuted)+" · "+tagEnd)
}

// showFeedDetail opens the detail of a row: the commit whole - its
// message and files - or the files not committed.
func (a *App) showFeedDetail(r feedRow, focus bool) {
	p := a.projectsPane
	f := a.loadFeed()
	title := r.st.Path + " · " + r.where()
	if text, ok := f.detail[r.key()]; ok {
		p.openDetail(title, text, focus)
		return
	}
	p.detailSeq++
	seq := p.detailSeq
	p.openDetail(title, a.feedDetailText(r, "", nil, nil), focus)
	go func() {
		g := gitx.New("", nil)
		var message string
		var files []gitx.Change
		var err error
		if r.commit != nil {
			message, _ = g.Run(r.st.Dir, "show", "-s", "--format=%B", r.commit.SHA)
			files, err = g.RangeChanges(r.st.Dir, g.CommitParent(r.st.Dir, r.commit.SHA), r.commit.SHA)
		} else {
			files, err = g.Changes(r.st.Dir)
		}
		a.tv.QueueUpdateDraw(func() {
			text := a.feedDetailText(r, strings.TrimSpace(message), files, err)
			f.detail[r.key()] = text
			if p.detailSeq == seq {
				p.setDetail(title, text)
			}
		})
	}()
}

// feedDetailText is a row's detail; files nil while they are read.
func (a *App) feedDetailText(r feedRow, message string, files []gitx.Change, err error) string {
	d := &detailBuf{}
	if r.commit != nil {
		d.title(r.commit.Subject)
		d.sub(shortSHA(r.commit.SHA) + " · " + r.commit.Author + " · " + r.commit.At.Format("2006-01-02 15:04"))
	} else {
		d.title(fmt.Sprintf("%d %s not committed", r.st.Files, plural(r.st.Files, "file", "files")))
		d.sub("last written " + humanAge(r.at()))
	}
	d.section("Where")
	d.kv("Repository", esc(r.st.Path))
	d.kv("Branch", tag(colBranch)+esc(firstOf(r.st.Branch, "detached HEAD"))+tagEnd)
	d.kv("Copy", esc(map[bool]string{true: "the clone", false: r.st.Where}[r.st.Where == "clone"]))
	d.kv("Directory", esc(tildePath(r.st.Dir)))
	if r.commit != nil {
		state := "pushed"
		if r.commit.Unpushed {
			state = tag(role("changes.unpushed")) + glyphAhead + " not pushed" + tagEnd
		}
		d.kv("Remote", state)
		d.kv("Seen", esc(humanAge(r.commit.Seen)))
		if body := strings.TrimSpace(strings.TrimPrefix(message, r.commit.Subject)); body != "" {
			d.section("Message")
			d.text(body)
		}
	}
	switch {
	case err != nil:
		d.section("Files")
		d.raw("  " + tag(colBad) + esc(err.Error()) + tagEnd + "\n")
	case files == nil:
		d.blank()
		d.raw(a.loadingLine("Reading the files…") + "\n")
	default:
		d.section(fmt.Sprintf("Files (%d)", len(files)))
		for i, c := range files {
			if i == 40 {
				d.raw(fmt.Sprintf("  %s… %d more%s\n", tag(colDim), len(files)-i, tagEnd))
				break
			}
			d.raw("  " + tag(role(fileRole(c.Kind))) + esc(c.Path) + tagEnd + lineCounts(c) + "\n")
		}
		d.blank()
		d.raw("  " + tag(colDim) + esc(a.keyName(scopeRepositories, "show_changes", "s", "Show Changes…")+" shows the diff") + tagEnd + "\n")
	}
	return d.String()
}

// feedRowActions are what can be done with a row of Changes.
func (a *App) feedRowActions(p *pane, r feedRow) []uiAction {
	clone := r.st.Where == "clone"
	project := func() forge.Project {
		if pr, ok := a.projByKey[projectKey{r.st.Instance, r.st.Path}]; ok {
			return pr
		}
		return forge.Project{Instance: r.st.Instance, PathWithNamespace: r.st.Path}
	}
	copyRow := worktreeRow{Instance: r.st.Instance, Path: r.st.Path, Branch: r.st.Branch, Dir: r.st.Dir}
	acts := []uiAction{
		{name: "Show Details", about: "Open the column on the right: the commit's message and files, or the files not committed.", keys: "Enter", rank: 5, run: p.enter},
		{name: "Show Changes…", about: "The diff, file by file: the commit's, read-only, or what is not committed, in the Changes dialog where it can be committed.", keys: "s", rank: 10,
			run: func() { a.feedChanges(r) }},
		{name: "Open", about: "Open the clone or the worktree in your default editor, as it is on disk.", keys: "o", also: []string{"Ctrl-O"}, rank: 15,
			run: func() { a.feedOpen(r, project(), copyRow, false) }},
		{name: "Open With…", about: "Choose the editor, then open the clone or the worktree there.", keys: "", rank: 16,
			run: func() { a.feedOpen(r, project(), copyRow, true) }},
		{name: "Show Commit Log", about: "What is out in the copy, newest first: diff, check out, branch from a commit.", keys: "L", rank: 20,
			run: func() {
				if clone {
					a.repositoryLog(project())
					return
				}
				a.worktreeLog(copyRow)
			}},
		{name: "Show in Repositories", about: "Go to the repository in the list of repositories.", keys: "", rank: 30,
			run: func() { a.goToProject(projectKey{r.st.Instance, r.st.Path}) }},
	}
	if r.commit != nil {
		sha := r.commit.SHA
		acts = append(acts, uiAction{name: "Copy Commit ID", about: "Copy the commit's full id to the clipboard.", keys: "y", rank: 40,
			run: func() { a.yank("commit id", sha) }})
	}
	return acts
}

// feedChanges shows a row's diff: a commit in the viewer, what is not
// committed in the Changes dialog.
func (a *App) feedChanges(r feedRow) {
	if r.commit != nil {
		a.showCommitView(r.st.Path, r.st.Dir, r.commit.SHA, r.commit.Subject, nil)
		return
	}
	if r.st.Where == "clone" {
		if pr, ok := a.projByKey[projectKey{r.st.Instance, r.st.Path}]; ok {
			a.showProjectChanges(pr)
			return
		}
	}
	a.showWorktreeChanges(worktreeRow{Instance: r.st.Instance, Path: r.st.Path, Branch: r.st.Branch, Dir: r.st.Dir})
}

// feedOpen opens a row's copy in an editor.
func (a *App) feedOpen(r feedRow, pr forge.Project, w worktreeRow, ask bool) {
	a.withEditor(ask, func(ed *editors.Editor) {
		if r.st.Where == "clone" {
			a.openProject(pr, ed)
			return
		}
		a.openWorktree(w, ed)
	})
}

// feedActions are what Changes itself can do, beside the list's.
func (a *App) feedActions() []uiAction {
	return []uiAction{
		{name: "Go to Changes", about: "What changed lately in every clone and worktree - commits and work not committed, newest first - in place of the repositories; ] too.", keys: "N", rank: 11,
			run: func() { a.showFeed(true) }},
		{name: "Go to Repository List", about: "The repositories again, in place of what changed lately; 1 or [ too.", keys: "", rank: 12,
			when: func() bool { return a.loadFeed().on },
			run:  func() { a.showFeed(false) }},
		{name: "Read Changes Now", about: "Look at every clone and worktree now rather than in a few seconds; it is done by itself all the time.", keys: "", rank: 13,
			when: func() bool { return a.loadFeed().on },
			run: func() {
				a.readFeed(func() { a.note("every clone and worktree read") })
			}},
	}
}

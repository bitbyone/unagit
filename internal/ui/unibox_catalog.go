package ui

import (
	"context"
	"fmt"
	"os"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/rivo/tview"

	"github.com/tobola/unagit/internal/forge"
	"github.com/tobola/unagit/internal/repodesc"
	"github.com/tobola/unagit/internal/unibox"
)

// unibox's catalog of repositories is what its envs' tasks are given by
// name (unibox repo ls), shown on the Sandboxes tab as Repos beside the
// tasks. With Index All Repositories on, unagit names every repository of
// its list there, for every env (unibox repo add -g, by the forge's
// address), and has unibox's agent describe each - the description kept
// in unibox's catalog and in unagit's, alike. It does so only when the
// list gains or loses a repository - every repository named first, each
// then waiting its turn to be described, one after another - and
// again for each only when asked (Regenerate Descriptions); a description
// edited by hand is never written over unasked. A description that
// cannot be had is tried once more, then marked failed with why.

// catalogState is the catalog as last read.
type catalogState struct {
	repos []unibox.CatalogRepo
	// errs are the envs whose repositories could not be read, and why.
	errs map[string]string
	read bool
	at   time.Time
}

// The steps of the sync, for one repository.
const (
	// syncAdd names it in the catalog, with the user's own description
	// where they wrote one; else its syncDescribe follows once every
	// repository is named.
	syncAdd = iota
	// syncDescribe has unibox's agent describe it again.
	syncDescribe
	// syncRemove forgets it, where unagit named it.
	syncRemove
	// syncCheckout tells unibox its clone is the repository's checkout,
	// which unibox's tasks mount rather than clone (unibox repo add of
	// the directory).
	syncCheckout
)

type syncJob struct {
	key  string
	kind int
	// dir is the clone a syncCheckout tells of.
	dir string
}

// catalogSync is what unagit does to the catalog: the record of it, kept
// in unibox-catalog.json, and the repositories still to do, one at a time.
type catalogSync struct {
	state  unibox.SyncState
	loaded bool
	// resumed says the repositories a quit left half done were taken up.
	resumed bool
	queue   []syncJob
	running bool
	current string
	// job is the spinner of a pass the user started; one that started on
	// its own spins nothing.
	job *bgJob
	// check waits for the list to settle before it is compared.
	check *time.Timer
}

// syncState is the record, read the first time it is wanted.
func (a *App) syncState() *unibox.SyncState {
	s := &a.catalogSync
	if !s.loaded {
		st, err := unibox.LoadSync(a.cfg.UniboxSyncPath())
		if err != nil {
			a.flash("what unagit put into unibox's catalog could not be read: " + err.Error())
		}
		s.state, s.loaded = st, true
	}
	return &s.state
}

func (a *App) saveSync() {
	if err := unibox.SaveSync(a.cfg.UniboxSyncPath(), *a.syncState()); err != nil {
		a.errorf("cannot keep what was put into unibox's catalog: %v", err)
	}
}

// recordSynced writes one repository's record.
func (a *App) recordSynced(key string, rec unibox.Synced) {
	a.syncState().Repos[key] = rec
	a.saveSync()
	a.catalogRedraw()
}

func (a *App) catalogRedraw() {
	if a.sandboxes != nil && a.sandboxes.repos && a.sandboxesPane != nil {
		a.sandboxesPane.reload()
	}
}

// readCatalog reads every env's repositories, behind the interface, after
// the overview has named the envs.
func (a *App) readCatalog(c *unibox.Client, o unibox.Overview, at time.Time) {
	names := make([]string, 0, len(o.Envs))
	for _, e := range o.Envs {
		names = append(names, e.Name)
	}
	repos, errs := c.Catalog(names)
	a.tv.QueueUpdateDraw(func() {
		a.catalog = catalogState{repos: repos, errs: errs, read: true, at: at}
		a.catalogRedraw()
	})
}

// listedRepos are the repositories the catalog is kept to: those of
// unagit's list that are not hidden and have an address a sandbox
// clones. A narrowing of the view - a tag, a server, the cloned only -
// is not a change of the list, or a filter would take repositories out
// of unibox.
func (a *App) listedRepos() map[string]forge.Project {
	out := map[string]forge.Project{}
	for _, pr := range a.projects {
		if a.cfg.Filters.IsHidden(pr.Instance, pr.PathWithNamespace) || a.httpsAddress(pr) == "" {
			continue
		}
		out[repodesc.Key(pr.Instance, pr.PathWithNamespace)] = pr
	}
	return out
}

// projectOfKey is the repository of unagit's list a key names.
func (a *App) projectOfKey(key string) (forge.Project, bool) {
	for _, pr := range a.projects {
		if repodesc.Key(pr.Instance, pr.PathWithNamespace) == key {
			return pr, true
		}
	}
	return forge.Project{}, false
}

// listMayHaveChanged is told whenever the list is drawn again: it is
// compared, once it has settled, with what the catalog was kept to.
func (a *App) listMayHaveChanged() {
	if !a.cfg.Integrations.UniboxCatalog || a.tv == nil {
		return
	}
	s := &a.catalogSync
	if s.check != nil {
		s.check.Stop()
	}
	s.check = time.AfterFunc(catalogSettle, func() {
		a.tv.QueueUpdateDraw(func() { a.syncCatalog(false, false) })
	})
}

// catalogSettle is how long the list must stay as it is before it is
// compared: a refresh redraws it many times.
const catalogSettle = 2 * time.Second

// syncCatalog brings the catalog to the list: names what it gained, and
// forgets what it lost of what unagit named. Unless forced it does
// nothing while the list is what it was at the last pass. shown makes the
// pass a job with a spinner.
func (a *App) syncCatalog(force, shown bool) {
	if !a.cfg.Integrations.UniboxCatalog || !a.uniboxOn() || len(a.projects) == 0 {
		return
	}
	st := a.syncState()
	s := &a.catalogSync
	if !s.resumed {
		// What a quit left half done is finished, not started again.
		s.resumed = true
		for _, key := range sortedKeys(st.Repos) {
			switch st.Repos[key].State {
			case unibox.SyncPending:
				kind := syncDescribe
				if st.Repos[key].Name == "" {
					kind = syncAdd
				}
				a.enqueue(syncJob{key: key, kind: kind})
			case unibox.SyncDescribing:
				a.enqueue(syncJob{key: key, kind: syncDescribe})
			}
		}
	}
	listed := a.listedRepos()
	keys := sortedKeys(listed)
	if !force && slices.Equal(keys, st.Listed) {
		a.queueCheckouts()
		a.runSync()
		return
	}
	for _, key := range keys {
		if _, known := st.Repos[key]; known {
			continue
		}
		st.Repos[key] = unibox.Synced{URL: a.httpsAddress(listed[key]), State: unibox.SyncPending, At: time.Now()}
		a.enqueue(syncJob{key: key, kind: syncAdd})
	}
	for _, key := range sortedKeys(st.Repos) {
		if _, ok := listed[key]; !ok {
			a.enqueue(syncJob{key: key, kind: syncRemove})
		}
	}
	st.Listed = keys
	a.queueCheckouts()
	a.saveSync()
	if shown && len(s.queue) > 0 && s.job == nil {
		s.job = a.startJob("Naming the repositories in unibox's catalog")
	}
	a.catalogRedraw()
	a.runSync()
}

// queueCheckouts tells unibox of each clone of a repository named in its
// catalog that it has not been told of: a clone made since, or one named
// before unagit told of clones. They go first, ahead of descriptions,
// which take minutes each.
func (a *App) queueCheckouts() {
	st := a.syncState()
	s := &a.catalogSync
	var first []syncJob
	for _, key := range sortedKeys(st.Repos) {
		rec := st.Repos[key]
		pr, ok := a.projectOfKey(key)
		if !ok || rec.Name == "" || !a.diskOf(pr.Instance, pr.PathWithNamespace).Cloned {
			continue
		}
		dir := a.projectDir(pr.Instance, pr.PathWithNamespace)
		if rec.Checkout == dir || s.current == key && s.running || slices.ContainsFunc(s.queue, func(q syncJob) bool { return q.key == key && q.kind == syncCheckout }) {
			continue
		}
		first = append(first, syncJob{key: key, kind: syncCheckout, dir: dir})
	}
	s.queue = append(first, s.queue...)
}

// enqueue puts a step in line, in place of one for the same repository.
func (a *App) enqueue(j syncJob) {
	s := &a.catalogSync
	s.queue = slices.DeleteFunc(s.queue, func(q syncJob) bool { return q.key == j.key })
	s.queue = append(s.queue, j)
}

// regenerateDescriptions has every repository unagit named described
// again, one after another, over what was written by hand too: the user
// asked for it.
func (a *App) regenerateDescriptions(keys []string) {
	if !a.uniboxOn() {
		a.flash("unibox is off - turn it on in Settings › Integrations")
		return
	}
	st := a.syncState()
	if len(keys) == 0 {
		a.flash("unagit named no repository in unibox's catalog yet - Index All Repositories does")
		return
	}
	for _, key := range keys {
		rec := st.Repos[key]
		if rec.URL == "" {
			pr, ok := a.projectOfKey(key)
			if !ok {
				continue
			}
			rec.URL = a.httpsAddress(pr)
		}
		rec.State, rec.Error, rec.At = unibox.SyncPending, "", time.Now()
		st.Repos[key] = rec
		a.enqueue(syncJob{key: key, kind: syncDescribe})
	}
	a.saveSync()
	if a.catalogSync.job == nil {
		a.catalogSync.job = a.startJob("Describing repositories in unibox")
	}
	a.catalogRedraw()
	a.runSync()
}

// runSync takes the next step, when none runs: every repository named
// first, then described one at a time, as each has unibox's agent read it
// in a sandbox.
func (a *App) runSync() {
	s := &a.catalogSync
	if s.running {
		return
	}
	if len(s.queue) == 0 {
		if s.job != nil {
			a.endJob(s.job)
			s.job = nil
			a.done("unibox's catalog is up to date")
		}
		return
	}
	c, err := a.uniboxClient()
	if err != nil {
		s.queue = nil
		a.runSync()
		return
	}
	j := s.queue[0]
	s.queue = s.queue[1:]
	st := a.syncState()
	rec, ok := st.Repos[j.key]
	if !ok {
		a.runSync()
		return
	}
	// The user's own description goes to unibox as it is: nothing writes
	// over it unless they ask for it again.
	own := ""
	if d, ok := a.descriptions().Get(j.key); ok && d.Manual() && j.kind == syncAdd {
		own = d.Text
	}
	if j.kind == syncDescribe {
		rec.State, rec.Error = unibox.SyncDescribing, ""
		st.Repos[j.key] = rec
		a.saveSync()
	}
	s.running, s.current = true, j.key
	a.catalogRedraw()
	e := a.logUnibox(syncTitle(j.kind, j.key), "repo", syncVerb(j.kind), firstOf(j.dir, rec.URL))
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), describeTimeout)
		defer cancel()
		text, err := a.syncStep(ctx, c, j, &rec, own)
		a.tv.QueueUpdateDraw(func() {
			e.end(a, syncSaid(j.kind, rec, err), err, false)
			s.running, s.current = false, ""
			a.syncStepDone(j, rec, text, own, err)
			a.runSync()
		})
	}()
}

// syncStep does one step against unibox, each call tried once more when
// it fails. It says the description unibox's agent wrote, if it wrote one.
func (a *App) syncStep(ctx context.Context, c *unibox.Client, j syncJob, rec *unibox.Synced, own string) (string, error) {
	kind := j.kind
	if kind == syncCheckout {
		if err := twice(ctx, func() error { _, err := c.AddRepo(ctx, j.dir); return err }); err != nil {
			return "", err
		}
		rec.Checkout = j.dir
		return "", nil
	}
	if kind == syncRemove {
		if !rec.Added || rec.Name == "" {
			return "", nil
		}
		return "", twice(ctx, func() error { return c.RemoveRepo(ctx, rec.Name) })
	}
	if kind == syncAdd || rec.Name == "" {
		var added unibox.Added
		if err := twice(ctx, func() (err error) { added, err = c.AddRepo(ctx, rec.URL); return }); err != nil {
			return "", err
		}
		rec.Name, rec.Added = firstOf(added.Repo, rec.Name), rec.Added || added.Added
	}
	if kind == syncAdd {
		if own != "" {
			return "", twice(ctx, func() error { return c.SetRepoDescription(ctx, rec.Name, own) })
		}
		return "", nil
	}
	var text string
	err := twice(ctx, func() (err error) { text, err = c.DescribeRepo(ctx, rec.Name); return })
	return text, err
}

// twice runs a call, and once more when it fails.
func twice(ctx context.Context, call func() error) error {
	err := call()
	if err == nil || ctx.Err() != nil {
		return err
	}
	return call()
}

// syncStepDone writes down what a step came to, on the event loop.
func (a *App) syncStepDone(j syncJob, rec unibox.Synced, text, own string, err error) {
	st := a.syncState()
	if _, still := st.Repos[j.key]; !still && j.kind != syncRemove {
		return
	}
	if j.kind == syncCheckout {
		// Told or not, the repository stays as it was named and described;
		// a failure is said in the log, and tried again on the next pass.
		if err == nil {
			was := st.Repos[j.key]
			was.Checkout = rec.Checkout
			st.Repos[j.key] = was
			a.saveSync()
		}
		a.rereadCatalog()
		a.catalogRedraw()
		return
	}
	rec.At = time.Now()
	switch {
	case j.kind == syncRemove && err == nil:
		delete(st.Repos, j.key)
	case err != nil:
		rec.State, rec.Error = unibox.SyncFailed, err.Error()
		st.Repos[j.key] = rec
	case j.kind == syncAdd && own == "":
		// Named: its description waits behind every repository still to
		// name, so the whole list is in the catalog first, each one
		// waiting for its description in turn.
		rec.State = unibox.SyncPending
		st.Repos[j.key] = rec
		a.catalogSync.queue = append(a.catalogSync.queue, syncJob{key: j.key, kind: syncDescribe})
		defer a.queueCheckouts()
	default:
		rec.State, rec.Error = unibox.SyncDone, ""
		st.Repos[j.key] = rec
		if text = strings.TrimSpace(text); text != "" && own == "" {
			if err := a.descriptions().Set(j.key, repodesc.Description{Text: text, By: uniboxProvider}); err != nil {
				a.errorf("cannot keep the description: %v", err)
			}
			if pr, ok := a.projectOfKey(j.key); ok {
				a.descriptionChanged(pr)
			}
		}
	}
	a.saveSync()
	if j.kind != syncDescribe && !slices.ContainsFunc(a.catalogSync.queue, func(q syncJob) bool { return q.kind != syncDescribe }) {
		// The last one named or forgotten: the catalog is read again, so
		// what was named stands in it as unibox has it.
		a.rereadCatalog()
	}
	a.catalogRedraw()
}

// rereadCatalog reads the catalog again once the steps that change what
// it names are done.
func (a *App) rereadCatalog() {
	if slices.ContainsFunc(a.catalogSync.queue, func(q syncJob) bool { return q.kind != syncDescribe }) {
		return
	}
	if c, err := a.uniboxClient(); err == nil {
		o := a.ubx.overview
		go a.readCatalog(c, o, time.Now())
	}
}

func syncVerb(kind int) string {
	switch kind {
	case syncCheckout:
		return "add"
	case syncRemove:
		return "rm"
	case syncDescribe:
		return "describe"
	}
	return "add"
}

func syncTitle(kind int, key string) string {
	_, name, _ := strings.Cut(key, " ")
	switch kind {
	case syncCheckout:
		return "Updating " + name + "'s checkout in the catalog"
	case syncRemove:
		return "Forgetting " + name + " in the catalog"
	case syncDescribe:
		return "Describing " + name
	}
	return "Naming " + name + " in the catalog"
}

func syncSaid(kind int, rec unibox.Synced, err error) string {
	if err != nil {
		return ""
	}
	switch kind {
	case syncCheckout:
		return rec.Name + "'s checkout is " + tildePath(rec.Checkout) + ", tasks mount it"
	case syncRemove:
		return "forgot " + rec.Name
	case syncDescribe:
		return rec.Name + " described"
	}
	return rec.Name + " named"
}

// pushDescription writes a description the user saved where unibox's
// catalog names the repository; one the catalog does not have stays
// unagit's.
func (a *App) pushDescription(pr forge.Project, key, text string) {
	if !a.uniboxOn() {
		return
	}
	name, ok := a.catalogNameOf(pr)
	if !ok {
		return
	}
	if strings.TrimSpace(text) == "" {
		text = "-"
	}
	a.uniboxDoThen("Describing "+name+" in unibox", func() {
		st := a.syncState()
		if rec, ok := st.Repos[key]; ok {
			rec.State, rec.Error, rec.At = unibox.SyncDone, "", time.Now()
			a.recordSynced(key, rec)
		}
	}, "repo", "describe", name, text)
}

// catalogNameOf is the name a repository of unagit's list has in the
// catalog, if the catalog has it.
func (a *App) catalogNameOf(pr forge.Project) (string, bool) {
	key := repodesc.Key(pr.Instance, pr.PathWithNamespace)
	if rec, ok := a.syncState().Repos[key]; ok && rec.Name != "" {
		return rec.Name, true
	}
	for _, r := range a.catalog.repos {
		if p, ok := a.catalogProject(r); ok && p.Instance == pr.Instance && p.PathWithNamespace == pr.PathWithNamespace {
			return r.Name, true
		}
	}
	return "", false
}

// catalogProject is the repository of unagit's list a repository of the
// catalog is: by its forge's address, or by its clone when the catalog
// names a directory.
func (a *App) catalogProject(r unibox.CatalogRepo) (forge.Project, bool) {
	if key := unibox.AddressKey(r.URL); key != "" {
		for _, pr := range a.projects {
			if unibox.AddressKey(a.httpsAddress(pr)) == key || unibox.AddressKey(pr.SSHURLToRepo) == key {
				return pr, true
			}
		}
		return forge.Project{}, false
	}
	dir := expandHome(r.URL)
	for _, pr := range a.projects {
		if a.diskOf(pr.Instance, pr.PathWithNamespace).Cloned && a.projectDir(pr.Instance, pr.PathWithNamespace) == dir {
			return pr, true
		}
	}
	return forge.Project{}, false
}

// catalogRow is one row of Repos: a repository of the catalog, or one
// unagit is still to name there; the repository of unagit's list it is,
// and what unagit did with it.
type catalogRow struct {
	repo      unibox.CatalogRepo
	inCatalog bool
	project   forge.Project
	listed    bool
	key       string
	synced    unibox.Synced
	hasSync   bool
}

func (r catalogRow) name() string {
	if r.inCatalog {
		return r.repo.Name
	}
	if r.synced.Name != "" {
		return r.synced.Name
	}
	return path.Base(r.project.PathWithNamespace)
}

// catalogRows are the catalog's repositories, then those unagit is still
// to name there, matched with unagit's list and its record.
func (a *App) catalogRows() []catalogRow {
	st := a.syncState()
	var rows []catalogRow
	seen := map[string]bool{}
	for _, r := range a.catalog.repos {
		row := catalogRow{repo: r, inCatalog: true}
		if pr, ok := a.catalogProject(r); ok {
			row.project, row.listed = pr, true
			row.key = repodesc.Key(pr.Instance, pr.PathWithNamespace)
		}
		if rec, ok := st.Repos[row.key]; ok && row.key != "" && !seen[row.key] {
			row.synced, row.hasSync = rec, true
			seen[row.key] = true
		}
		rows = append(rows, row)
	}
	for _, key := range sortedKeys(st.Repos) {
		if seen[key] {
			continue
		}
		row := catalogRow{key: key, synced: st.Repos[key], hasSync: true}
		row.project, row.listed = a.projectOfKey(key)
		if !row.listed {
			_, p, _ := strings.Cut(key, " ")
			row.project = forge.Project{PathWithNamespace: p}
		}
		rows = append(rows, row)
	}
	return rows
}

// catalogHay is what a row is found by.
func (a *App) catalogHay(r catalogRow) string {
	return strings.Join(append([]string{r.name(), r.repo.URL, r.repo.From, r.repo.Description, r.project.PathWithNamespace, r.synced.State}, r.repo.Envs...), " ")
}

// catalogMark is a row's mark and its colour: synced by unagit, failed,
// under way, waiting.
func (a *App) catalogMark(r catalogRow) (string, string) {
	if !r.hasSync {
		return "", ""
	}
	switch r.synced.State {
	case unibox.SyncFailed:
		return glyphSyncFailed, "sandboxes.sync_failed"
	case unibox.SyncDescribing:
		return spinnerGlyph(a.spinFrame), "sandboxes.synced"
	case unibox.SyncPending:
		return glyphSyncWaiting, "sandboxes.sync_waiting"
	}
	return glyphSynced, "sandboxes.synced"
}

// catalogFrom says who names a repository - the team or the person - and
// whether unibox's tasks mount its checkout rather than cloning it.
func catalogFrom(r catalogRow) string {
	switch {
	case !r.inCatalog:
		return "-"
	case r.repo.Yours() && r.repo.Checkout != "":
		return "yours · mount"
	case r.repo.Yours():
		return "yours"
	case r.repo.Checkout != "":
		return "team · mount"
	}
	return "team"
}

// catalogEnvs says for which envs it is named.
func catalogEnvs(r catalogRow) string {
	switch {
	case !r.inCatalog:
		return "-"
	case r.repo.Everywhere():
		return "every env"
	}
	return strings.Join(r.repo.Envs, ", ")
}

// catalogDescription is a row's description on one line: the catalog's,
// or unagit's while the catalog has none yet.
func (a *App) catalogDescription(r catalogRow) string {
	text := r.repo.Description
	if text == "" && r.listed {
		if d, ok := a.descriptionOf(r.project.Instance, r.project.PathWithNamespace); ok {
			text = d.Text
		}
	}
	if r.hasSync && text == "" {
		switch r.synced.State {
		case unibox.SyncFailed:
			text = r.synced.Error
		case unibox.SyncPending:
			text = "waiting for description"
		case unibox.SyncDescribing:
			text = "being described…"
		}
	}
	return strings.Join(strings.Fields(text), " ")
}

// drawCatalog fills the pane with Repos: the catalog's repositories.
func (a *App) drawCatalog(p *pane) {
	v := a.sandboxes
	previous := p.selectedIndex()
	p.table.Clear()
	p.kept.reset()
	if problem := a.sandboxesProblem(); problem != "" {
		p.table.SetCell(0, 0, tview.NewTableCell("").SetSelectable(false))
		p.table.SetCell(1, 0, tview.NewTableCell(" "+tag(role("sandboxes.problem"))+esc(problem)+tagEnd).SetSelectable(false).SetExpansion(1))
		return
	}
	var names, froms, envs, descs []int
	for _, r := range v.catalog {
		names = append(names, cells(r.name()))
		froms = append(froms, cells(catalogFrom(r)))
		envs = append(envs, cells(catalogEnvs(r)))
		descs = append(descs, cells(a.catalogDescription(r)))
	}
	nameCol := flexColumn("REPO", names, 10, 2)
	fromCol := flexColumn("FROM", froms, 4, 0.5)
	envsCol := flexColumn("ENVS", envs, 6, 1)
	descCol := flexColumn("DESCRIPTION", descs, 12, 4)
	envsCol.drop, fromCol.drop = 1, 2
	spare := layoutColumns(p.contentWidth()-1, fixedColumn(1), nameCol, fromCol, envsCol, descCol)
	descCol.width += max(0, spare)
	heading := role("sandboxes.header")
	p.table.SetCell(0, 0, tview.NewTableCell(rowText(withHeadingIcons([]field{
		{width: 1},
		{text: "REPO", width: nameCol.width, colour: heading},
		{text: "FROM", width: fromCol.width, colour: heading},
		{text: "ENVS", width: envsCol.width, colour: heading},
		{text: "DESCRIPTION", width: descCol.width, colour: heading},
	}))).SetSelectable(false).SetExpansion(1))
	for i, r := range v.catalog {
		mark, markRole := a.catalogMark(r)
		row := []field{{width: 1}}
		if mark != "" {
			row[0] = field{text: mark, width: 1, colour: role(markRole)}
		}
		descRole := "sandboxes.description"
		if r.hasSync && r.repo.Description == "" {
			switch r.synced.State {
			case unibox.SyncFailed:
				descRole = "sandboxes.sync_failed"
			case unibox.SyncPending, unibox.SyncDescribing:
				descRole = "sandboxes.sync_waiting"
			}
		}
		row = append(row,
			field{text: r.name(), width: nameCol.width, colour: role("sandboxes.repo_name")},
			field{text: catalogFrom(r), width: fromCol.width, colour: role("sandboxes.repo_from")},
			field{text: catalogEnvs(r), width: envsCol.width, colour: role("sandboxes.env")},
			field{text: a.catalogDescription(r), width: descCol.width, colour: role(descRole)})
		p.table.SetCell(i+1, 0, tview.NewTableCell(rowText(row)).SetReference(i).SetExpansion(1))
	}
	if len(v.catalog) == 0 {
		empty := "No repository in unibox's catalog - Index All Repositories names those of your list, a on an env's index one."
		switch {
		case p.query != "":
			empty = "No repository matches."
		case !a.catalog.read:
			empty = "Reading unibox's catalog…"
		}
		p.table.SetCell(1, 0, tview.NewTableCell(" "+tag(colMuted)+esc(empty)+tagEnd).SetSelectable(false).SetExpansion(1))
		return
	}
	p.selectRow(previous, 1)
}

// catalogHeadline is the pane's header over Repos.
func (a *App) catalogHeadline() string {
	v := a.sandboxes
	var synced, failed, waiting int
	for _, r := range v.catalog {
		if !r.hasSync {
			continue
		}
		switch r.synced.State {
		case unibox.SyncFailed:
			failed++
		case unibox.SyncDone:
			synced++
		default:
			waiting++
		}
	}
	parts := []string{tag(colMuted) + counted(len(v.catalog), "repository", "repositories") + tagEnd}
	if synced > 0 {
		parts = append(parts, tag(role("sandboxes.synced"))+fmt.Sprintf("%s %d by unagit", glyphSynced, synced)+tagEnd)
	}
	if waiting > 0 {
		parts = append(parts, tag(role("sandboxes.sync_waiting"))+fmt.Sprintf("%s %d waiting for description", glyphSyncWaiting, waiting)+tagEnd)
	}
	if failed > 0 {
		parts = append(parts, tag(role("sandboxes.sync_failed"))+fmt.Sprintf("%s %d failed", glyphSyncFailed, failed)+tagEnd)
	}
	if a.cfg.Integrations.UniboxCatalog {
		parts = append(parts, tag(colMuted)+"indexing your list"+tagEnd)
	}
	if n := len(a.catalog.errs); n > 0 {
		parts = append(parts, tag(role("sandboxes.problem"))+counted(n, "env", "envs")+" unread"+tagEnd)
	}
	return strings.Join(parts, tag(colMuted)+" · "+tagEnd)
}

// catalogDetailText is a row's detail: everything the catalog says of it,
// above all its description, and what unagit did with it.
func (a *App) catalogDetailText(r catalogRow) string {
	d := &detailBuf{}
	d.title(r.name())
	if r.hasSync && r.synced.State == unibox.SyncFailed {
		d.raw(tag(role("sandboxes.sync_failed")) + glyphSyncFailed + " " + tagEnd + tag(role("sandboxes.sync_failed")) + "[::b]Description failed[::-]" + tagEnd + "\n")
		d.text(r.synced.Error)
		d.raw("  " + tag(colDim) + "tried twice " + esc(humanAge(r.synced.At)) + " - Regenerate Description tries again" + tagEnd + "\n")
	}
	if r.inCatalog {
		rp := r.repo
		d.section("Description")
		switch {
		case rp.TeamDescription != "" || rp.YourDescription != "":
			if rp.TeamDescription != "" {
				d.kv("Team's", "")
				d.text(rp.TeamDescription)
			}
			if rp.YourDescription != "" {
				if rp.TeamDescription != "" {
					d.blank()
				}
				d.text(rp.YourDescription)
			}
		case rp.Description != "":
			d.text(rp.Description)
		default:
			d.raw("  " + tag(colMuted) + "none yet" + tagEnd + "\n")
		}
		d.section("Catalog")
		d.kv("Name", esc(rp.Name))
		d.kv("Address", esc(rp.URL))
		d.kv("From", esc(catalogFromLong(rp.From)))
		d.kv("Envs", esc(catalogEnvs(r)))
		role := "work - a task works in it"
		if rp.Context != nil && *rp.Context || rp.Context == nil && rp.Default == "always" {
			role = "context - read, kept on its ref"
		}
		d.kv("Role", esc(role))
		d.kv("Ref", esc(firstOf(rp.Ref, "the forge's default branch")))
		d.kv("Default", esc(firstOf(rp.Default, "off")+" "+catalogDefaultFrom(rp)))
		if rp.Instructions != "" {
			d.section("Instructions")
			d.text(rp.Instructions)
		}
	}
	if r.listed && r.project.Instance != "" {
		d.section("In unagit")
		d.kv("Repository", esc(r.project.PathWithNamespace))
		if desc, ok := a.descriptionOf(r.project.Instance, r.project.PathWithNamespace); ok {
			d.kv("Description", esc(a.describedBy(desc)))
		} else {
			d.kv("Description", tag(colMuted)+"none"+tagEnd)
		}
	}
	if r.hasSync {
		d.section("Synced by unagit")
		state := map[string]string{unibox.SyncPending: "waiting its turn", unibox.SyncDescribing: "being described now",
			unibox.SyncDone: "named and described", unibox.SyncFailed: "failed"}[r.synced.State]
		d.kv("State", esc(state)+tag(colDim)+" · "+esc(humanAge(r.synced.At))+tagEnd)
		if r.synced.Added {
			d.kv("Named by", "unagit, for every env")
		} else if r.synced.Name != "" {
			d.kv("Named by", "the catalog had it already")
		}
	}
	if errs := a.catalog.errs; len(errs) > 0 {
		d.section("Envs not read")
		for _, env := range sortedKeys(errs) {
			d.kv(env, tag(colBad)+esc(errs[env])+tagEnd)
		}
	}
	return d.String()
}

func catalogFromLong(from string) string {
	return firstOf(map[string]string{"repo": "the team's, every env of its env repository", "env": "the team's, this env",
		"yours-all": "yours, every env", "yours-env-repo": "yours, the envs of an env repository", "yours": "yours, this env"}[from], from)
}

func catalogDefaultFrom(r unibox.CatalogRepo) string {
	if strings.HasPrefix(r.DefaultFrom, "yours") {
		return "(yours)"
	}
	return ""
}

// catalogRowActions are what can be done with a repository of Repos.
func (a *App) catalogRowActions(r catalogRow) []uiAction {
	listed := func() bool { return r.listed && r.project.Instance != "" }
	return []uiAction{
		{name: "Show Details", about: "Open the column on the right: the description, where the catalog has it from, its envs, what unagit did with it.", keys: "Enter", rank: 5,
			run: func() { a.sandboxes.showCatalogDetail(true) }},
		{name: "Show in Repositories", about: "Switch to Repositories with the cursor on this repository.", keys: "o", rank: 10, when: listed,
			run: func() { a.showCatalogProject(r) }},
		a.editDescriptionAction(func() (forge.Project, bool) {
			if !listed() {
				a.flash("no repository of your list is this one - its description is unibox's, unibox repo describe changes it")
				return forge.Project{}, false
			}
			return r.project, true
		}),
		{name: "Regenerate Description", about: "Have unibox's agent read the repository again and write what it is, over what was there, yours too.", rank: 20,
			aliases: []string{"describe", "retry"}, when: listed,
			run: func() {
				if !listed() {
					a.flash("no repository of your list is this one")
					return
				}
				key := repodesc.Key(r.project.Instance, r.project.PathWithNamespace)
				if _, ok := a.syncState().Repos[key]; !ok {
					a.syncState().Repos[key] = unibox.Synced{URL: a.httpsAddress(r.project), Name: r.repo.Name, State: unibox.SyncPending, At: time.Now()}
				}
				a.regenerateDescriptions([]string{key})
			}},
		{name: "Open in Browser", about: "Open the repository's page on its server.", keys: "w", rank: 30,
			when: func() bool { return r.project.WebURL != "" },
			run: func() {
				if r.project.WebURL == "" {
					a.flash("no page of the repository is known")
					return
				}
				a.openWeb(r.project.WebURL)
			}},
	}
}

// showCatalogProject goes to the repository of unagit's list a row of
// Repos is.
func (a *App) showCatalogProject(r catalogRow) {
	if !r.listed || r.project.Instance == "" {
		a.flash("no repository of your list is this one")
		return
	}
	a.goToProject(projectKey{r.project.Instance, r.project.PathWithNamespace})
}

// catalogActions are what Repos itself can do.
func (a *App) catalogActions() []uiAction {
	v := a.sandboxes
	on := a.cfg.Integrations.UniboxCatalog
	name := "Index All Repositories"
	if on {
		name = "Stop Indexing Repositories"
	}
	return []uiAction{
		{name: "Go to Repos", about: "Show unibox's catalog of repositories in place of the tasks: who names each, for which envs, what it is; ] too, [ back.", keys: "P", rank: 41,
			run: func() { v.showRepos(true) }},
		{id: "index_all_repositories", name: name, about: "Name every repository of your list in unibox's catalog, for every env, and have each described - again whenever the list gains or loses one; again stops it.",
			rank: 46, aliases: []string{"sync", "catalog", "repo add"}, run: a.toggleCatalogIndex},
		{name: "Regenerate Descriptions", about: "Have unibox's agent describe again every repository unagit named, one after another, over what was there, yours too.",
			rank: 47, aliases: []string{"describe", "retry"}, run: func() { a.regenerateDescriptions(sortedKeys(a.syncState().Repos)) }},
	}
}

// toggleCatalogIndex turns Index All Repositories on, which names what is
// not named yet at once, or off, which leaves the catalog as it is.
func (a *App) toggleCatalogIndex() {
	on := !a.cfg.Integrations.UniboxCatalog
	if on && !a.uniboxOn() {
		a.flash("unibox is off - turn it on in Settings › Integrations")
		return
	}
	a.cfg.Integrations.UniboxCatalog = on
	if err := a.cfg.Save(); err != nil {
		a.errorf("cannot save the config: %v", err)
		return
	}
	if !on {
		a.catalogSync.queue = nil
		a.note("Your repositories are no longer put into unibox's catalog; those there stay")
		a.catalogRedraw()
		return
	}
	a.note("Naming your repositories in unibox's catalog, one after another")
	a.syncCatalog(true, true)
}

// expandHome is a path with ~ for the home directory made whole.
func expandHome(p string) string {
	if rest, ok := strings.CutPrefix(p, "~"); ok {
		if home, err := os.UserHomeDir(); err == nil {
			return home + rest
		}
	}
	return p
}

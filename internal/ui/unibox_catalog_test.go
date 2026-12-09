package ui

import (
	"maps"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"

	"github.com/tobola/unagit/internal/repodesc"
	"github.com/tobola/unagit/internal/unibox"
	"github.com/tobola/unagit/internal/unibox/uniboxtest"
)

// catalogAnswers are the catalog of the overview's envs: the team's adrs
// in web, and gateway named by the person for every env - its address
// the fixture server's, which only the started app knows, so the test
// writes it in with Answer.
func catalogAnswers() map[string]uniboxtest.Answer {
	return map[string]uniboxtest.Answer{
		"repo ls -e web --json": uniboxtest.JSON(`{"api_version":2,"env":"web","repos":{}}`),
		"repo ls -e api --json": uniboxtest.JSON(`{"api_version":2,"env":"api","repos":{}}`),
	}
}

func gatewayCatalog(url string) (web, api string) {
	gateway := `"gateway":{"url":"` + url + `","from":"yours-all","description":"The rate limiting gateway.","your_description":"The rate limiting gateway."}`
	web = `{"api_version":2,"env":"web","repos":{"adrs":{"url":"https://gl.test/arch/adrs.git","default":"always","from":"repo","description":"the decisions","team_description":"the decisions"},` + gateway + `}}`
	api = `{"api_version":2,"env":"api","repos":{` + gateway + `}}`
	return web, api
}

// TestReposListsUniboxsCatalog: ] puts Repos in the pane in place of the
// tasks - who names each repository, for which envs, what it is - one
// named for every env being one row; its detail says the rest, and o goes
// to the repository in Repositories.
func TestReposListsUniboxsCatalog(t *testing.T) {
	t.Parallel()
	fake, prepare := fakeUnibox(t, catalogAnswers())
	a, sc, srv := newTestAppSrv(t, prepare)
	web, api := gatewayCatalog(srv.URL + "/acme/gateway.git")
	fake.Answer(t, "repo ls -e web --json", web)
	fake.Answer(t, "repo ls -e api --json", api)
	resizeApp(a, sc, 180, 44)
	openSandboxes(t, a, sc)
	waitFor(t, a, sc, "Tasks [t]")
	typeRunes(sc, "P")
	waitFor(t, a, sc, "Repos [P]")
	// The catalog as the test wrote it, which the read at the start may
	// have missed.
	typeRunes(sc, "R")
	for _, want := range []string{"REPO", "adrs", "team", "the decisions", "gateway", "every env", "The rate limiting gateway."} {
		waitFor(t, a, sc, want)
	}
	if n := onLoop(a, func() int { return len(a.sandboxes.catalog) }); n != 2 {
		t.Fatalf("the catalog has %d rows, not adrs and gateway once each", n)
	}
	assertLegible(t, a, sc, "Repos")
	selectCatalogRow(t, a, "gateway")
	waitDetail(t, a, "yours, every env")
	waitDetail(t, a, "acme/gateway")
	typeRunes(sc, "o")
	waitEditorState(t, a, func() bool {
		inst, path := a.selectedProjectOf(a.projectsPane)
		return a.currentTab() == pageProjects && inst != "" && path == "acme/gateway"
	})
	// t brings the tasks back.
	typeRunes(sc, "5")
	waitFor(t, a, sc, "Repos [P]")
	typeRunes(sc, "t")
	waitFor(t, a, sc, "billing-5e6f7a8b")
}

// selectCatalogRow puts the cursor of Repos on a repository by its name.
func selectCatalogRow(t *testing.T, a *App, name string) {
	t.Helper()
	found := onLoop(a, func() bool {
		v := a.sandboxes
		for i, r := range v.catalog {
			if r.name() == name {
				v.focus(v.pane.table)
				v.pane.table.Select(i+1, 0)
				return true
			}
		}
		return false
	})
	if !found {
		t.Fatalf("no repository %s in Repos", name)
	}
	waitEditorState(t, a, func() bool {
		r, ok := a.sandboxes.catalogAt(a.sandboxesPane.selectedIndex())
		return ok && r.name() == name
	})
}

// TestIndexingNamesAndDescribesEachRepository: Index All Repositories
// names every repository of the list in the catalog for every env, all of
// them first, then has unibox's agent describe each in turn, the description
// kept in unagit too; the one written by hand goes to unibox as it is,
// and one whose description fails twice is marked failed, with why.
// Nothing happens again while the list stays as it is.
func TestIndexingNamesAndDescribesEachRepository(t *testing.T) {
	t.Parallel()
	more := catalogAnswers()
	more["repo add * -g --json"] = uniboxtest.JSON(`{"api_version":2,"ok":true,"repo":"gateway","added":true}`)
	more["repo describe gateway --ai --json"] = uniboxtest.Failure("sandbox_not_found", "unibox cannot read gateway", 1)
	more["repo describe gateway Invoices. --json"] = uniboxtest.OK("repository gateway is described for every env")
	fake, prepare := fakeUnibox(t, more)
	a, sc, _ := newTestAppSrv(t, prepare)
	// billing's description is the user's, written before.
	changeOnLoop(a, func() {
		pr := a.projects[1]
		must(t, a.descriptions().Set(repodesc.Key(pr.Instance, pr.PathWithNamespace), repodesc.Description{Text: "Invoices."}))
	})
	resizeApp(a, sc, 180, 44)
	openSandboxes(t, a, sc)
	typeRunes(sc, "]")
	waitFor(t, a, sc, "Repos [P]")
	sc.InjectKey(tcell.KeyRune, ':', tcell.ModNone)
	waitFor(t, a, sc, "Index All Repositories")
	typeRunes(sc, "Index All Rep")
	sc.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)

	waitEditorState(t, a, func() bool {
		st := a.syncState()
		return len(st.Repos) == 2 && !a.catalogSync.running && len(a.catalogSync.queue) == 0
	})
	repos := onLoop(a, func() map[string]unibox.Synced { return maps.Clone(a.syncState().Repos) })
	var gateway, billing unibox.Synced
	for key, rec := range repos {
		if strings.HasSuffix(key, "acme/gateway") {
			gateway = rec
		} else {
			billing = rec
		}
	}
	if gateway.State != unibox.SyncFailed || !strings.Contains(gateway.Error, "cannot read gateway") {
		t.Fatalf("gateway's description failed and is not marked so: %+v", gateway)
	}
	if billing.State != unibox.SyncDone || !billing.Added {
		t.Fatalf("billing is not named and described: %+v", billing)
	}
	describes := 0
	for _, c := range fake.Calls() {
		if c == "repo describe gateway --ai --json" {
			describes++
		}
	}
	// Every repository is named before any is described.
	lastAdd, firstDescribe := -1, -1
	for i, c := range fake.Calls() {
		switch {
		case strings.HasPrefix(c, "repo add "):
			lastAdd = i
		case strings.HasSuffix(c, "--ai --json") && firstDescribe < 0:
			firstDescribe = i
		}
	}
	if lastAdd < 0 || firstDescribe < lastAdd {
		t.Fatalf("a repository was described before every one was named:\n%s", strings.Join(fake.Calls(), "\n"))
	}
	if describes != 2 {
		t.Fatalf("gateway's description was asked %d times, not twice:\n%s", describes, strings.Join(fake.Calls(), "\n"))
	}
	// billing's own text went to unibox, under the name the stand-in
	// gives every repository; unibox's agent never read it.
	if !fake.Called("repo describe gateway Invoices. --json") {
		t.Fatalf("billing's own description did not go to unibox:\n%s", strings.Join(fake.Calls(), "\n"))
	}
	waitFor(t, a, sc, "1 failed")

	// The list as it was: a pass asks unibox nothing more.
	calls := len(fake.Calls())
	changeOnLoop(a, func() { a.syncCatalog(false, false) })
	if again := onLoop(a, func() int {
		if a.catalogSync.running {
			return -1
		}
		return len(a.catalogSync.queue)
	}); again != 0 {
		t.Fatalf("the list did not change and %d repositories were taken again", again)
	}
	adds := 0
	for _, c := range fake.Calls()[calls:] {
		if strings.HasPrefix(c, "repo add") || strings.HasPrefix(c, "repo describe") {
			adds++
		}
	}
	if adds != 0 {
		t.Fatalf("unibox was asked again:\n%s", strings.Join(fake.Calls()[calls:], "\n"))
	}

	// A repository leaving the list is forgotten in the catalog, as unagit
	// named it.
	changeOnLoop(a, func() {
		pr := a.projects[1]
		a.cfg.Filters.ToggleHidden(pr.Instance, pr.PathWithNamespace)
		a.syncCatalog(false, false)
	})
	waitCalled(t, a, fake, "repo rm gateway -g --json")
}

// TestADescriptionIsWrittenOrGenerated: i on a repository opens its
// Description; what is typed and saved is the user's, shown in the
// detail; Generate has unibox's agent write it into the field, and saved
// it stays unibox's.
func TestADescriptionIsWrittenOrGenerated(t *testing.T) {
	t.Parallel()
	more := catalogAnswers()
	more["repo add * -g --json"] = uniboxtest.JSON(`{"api_version":2,"ok":true,"repo":"gateway","added":false}`)
	more["repo describe gateway --ai --json"] = uniboxtest.JSON(`{"api_version":2,"ok":true,"repo":"gateway","description":"Limits the rate of every API call."}`)
	_, prepare := fakeUnibox(t, more)
	a, sc, _ := newTestAppSrv(t, prepare)
	resizeApp(a, sc, 160, 44)
	waitFor(t, a, sc, "acme/gateway")
	key := onLoop(a, func() string {
		pr := a.projects[0]
		return repodesc.Key(pr.Instance, pr.PathWithNamespace)
	})

	typeRunes(sc, "i")
	waitFor(t, a, sc, "Description · acme/gateway")
	waitFor(t, a, sc, "no description yet")
	typeRunes(sc, "The front door.")
	sc.InjectKey(tcell.KeyCtrlS, 0, tcell.ModCtrl)
	waitGone(t, a, sc, "Description · acme/gateway")
	waitEditorState(t, a, func() bool {
		d, ok := a.descriptions().Get(key)
		return ok && d.Text == "The front door." && d.Manual()
	})
	sc.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	waitFor(t, a, sc, "DESCRIPTION")
	waitFor(t, a, sc, "The front door.")
	waitFor(t, a, sc, "written by you")

	typeRunes(sc, "i")
	waitFor(t, a, sc, "Description · acme/gateway")
	sc.InjectKey(tcell.KeyEsc, 0, tcell.ModNone)
	typeRunes(sc, "g")
	waitFor(t, a, sc, "Limits the rate of every API call.")
	waitFor(t, a, sc, "generated by unibox just now")
	sc.InjectKey(tcell.KeyCtrlS, 0, tcell.ModCtrl)
	waitGone(t, a, sc, "Description · acme/gateway")
	waitEditorState(t, a, func() bool {
		d, ok := a.descriptions().Get(key)
		return ok && d.Text == "Limits the rate of every API call." && d.By == uniboxProvider
	})
}

// TestTheDescriptionDialogFits: the Description dialog in its frame and
// legible at every size.
func TestTheDescriptionDialogFits(t *testing.T) {
	t.Parallel()
	a, sc := newTestApp(t)
	waitFor(t, a, sc, "acme/gateway")
	for _, size := range []struct{ w, h int }{{140, 40}, {80, 24}, {60, 20}} {
		resizeApp(a, sc, size.w, size.h)
		changeOnLoop(a, func() { a.showDescription(a.projects[0]) })
		waitFor(t, a, sc, "Description · ")
		assertFormFits(t, a, sc, frontForm(a), "Description", "Save", "Generate", "Cancel")
		assertLegible(t, a, sc, "the description dialog")
		sc.InjectKey(tcell.KeyEsc, 0, tcell.ModNone)
		sc.InjectKey(tcell.KeyEsc, 0, tcell.ModNone)
		waitGone(t, a, sc, "Description · ")
	}
}

// TestARepositoryWaitingForItsDescriptionSaysSo: a repository unagit is
// still to describe wears the waiting mark, and its description column
// says what it waits for, until it is described.
func TestARepositoryWaitingForItsDescriptionSaysSo(t *testing.T) {
	t.Parallel()
	_, prepare := fakeUnibox(t, catalogAnswers())
	a, sc, srv := newTestAppSrv(t, prepare)
	resizeApp(a, sc, 160, 40)
	openSandboxes(t, a, sc)
	changeOnLoop(a, func() {
		pr := a.projects[1]
		a.syncState().Repos[repodesc.Key(pr.Instance, pr.PathWithNamespace)] = unibox.Synced{URL: srv.URL + "/acme/billing.git", State: unibox.SyncPending}
	})
	typeRunes(sc, "]")
	waitFor(t, a, sc, glyphSyncWaiting+" billing")
	waitFor(t, a, sc, "waiting for description")
	waitFor(t, a, sc, glyphSyncWaiting+" 1 waiting for description")
	assertLegible(t, a, sc, "a repository waiting for its description")
}

// TestACloneIsToldToUniboxAsTheRepositorysCheckout: once a repository
// unagit named in the catalog is cloned, unibox is told the clone is its
// checkout - unibox repo add of the directory - so its tasks mount it
// rather than clone it; told once, it is not told again.
func TestACloneIsToldToUniboxAsTheRepositorysCheckout(t *testing.T) {
	t.Parallel()
	more := catalogAnswers()
	more["repo add * -g --json"] = uniboxtest.JSON(`{"api_version":2,"ok":true,"repo":"gateway","added":true}`)
	more["repo describe gateway --ai --json"] = uniboxtest.JSON(`{"api_version":2,"ok":true,"description":"The gateway."}`)
	fake, prepare := fakeUnibox(t, more)
	a, sc, _ := newTestAppSrv(t, prepare)
	resizeApp(a, sc, 180, 44)
	openSandboxes(t, a, sc)
	typeRunes(sc, "]")
	waitFor(t, a, sc, "Repos [P]")
	changeOnLoop(a, func() { a.cfg.Integrations.UniboxCatalog = true; a.syncCatalog(true, false) })
	idle := func() bool {
		return !a.catalogSync.running && len(a.catalogSync.queue) == 0 && len(a.syncState().Repos) == 2
	}
	waitEditorState(t, a, idle)

	key, dir := "", ""
	changeOnLoop(a, func() {
		pr := a.projects[0]
		key, dir = repodesc.Key(pr.Instance, pr.PathWithNamespace), a.projectDir(pr.Instance, pr.PathWithNamespace)
		d := a.disk[projectKey{pr.Instance, pr.PathWithNamespace}]
		d.Cloned = true
		a.disk[projectKey{pr.Instance, pr.PathWithNamespace}] = d
		a.syncCatalog(false, false)
	})
	waitCalled(t, a, fake, "repo add "+dir+" -g --json")
	waitEditorState(t, a, func() bool { return idle() && a.syncState().Repos[key].Checkout == dir })

	calls := len(fake.Calls())
	changeOnLoop(a, func() { a.syncCatalog(false, false) })
	waitEditorState(t, a, idle)
	for _, c := range fake.Calls()[calls:] {
		if strings.HasPrefix(c, "repo add") {
			t.Fatalf("unibox was told again:\n%s", strings.Join(fake.Calls()[calls:], "\n"))
		}
	}
}

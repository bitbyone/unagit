package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/rivo/tview"

	"github.com/tobola/unagit/internal/forge"
	"github.com/tobola/unagit/internal/workspace"
)

// A grouped worktree can also be put together from branches there are,
// from any screen: New Worktree from Branches… asks for the folder's name,
// then takes in one repository after another, each found by typing and
// given a branch it has the same way. The list of what is taken stays open
// between them - a adds, Enter changes a branch, x leaves one out - and c
// makes the folder the way Ctrl-W on marks does, whole or not at all.
// Nothing is made before c, so the list can be changed freely.

// worktreeDraft is the grouped worktree being put together.
type worktreeDraft struct {
	name    string
	members []draftMember
	// query is what the search for a repository had typed last: coming back
	// from a repository's branches finds it as it was.
	query string
}

// draftMember is a repository taken in, and the branch it is checked out on.
type draftMember struct {
	choice groupChoice
	branch string
}

// newWorktreeTitle heads the dialogs of the draft.
const newWorktreeTitle = "New worktree"

func (a *App) newWorktreeAction() uiAction {
	return uiAction{name: "New Worktree from Branches…", about: "Put a folder together of several repositories, each checked out on a branch it has already: name it, then add the repositories one at a time and pick each one's branch.",
		keys: "", rank: 506, aliases: []string{"worktree", "group", "branches"}, run: a.startWorktreeDraft}
}

// startWorktreeDraft asks for the folder's name, then goes on to the first
// repository.
func (a *App) startWorktreeDraft() {
	d := &worktreeDraft{}
	a.askFolderName(d, "Next", func() { a.addToDraft(d) }, nil)
}

// askFolderName asks what the folder is called, button going on; Cancel
// goes back, or nowhere for the first question.
func (a *App) askFolderName(d *worktreeDraft, button string, then, back func()) {
	form := tview.NewForm()
	styleForm(form)
	form.AddInputField(labelGroupFolder, d.name, 0, nil, nil)
	form.AddTextView("", "under "+tildePath(workspace.GroupsRoot(a.cfg.Root())), 0, 1, true, false)
	form.AddButton(button, func() {
		name := workspace.Sanitize(strings.TrimSpace(form.GetFormItemByLabel(labelGroupFolder).(*tview.InputField).GetText()))
		if name == "" {
			a.flash("enter a name for the folder")
			return
		}
		if dir := filepath.Join(workspace.GroupsRoot(a.cfg.Root()), name); workspace.Exists(dir) {
			a.flash(tildePath(dir) + " already exists - choose another name")
			return
		}
		d.name = name
		a.closeModal(pageForm)
		then()
	})
	form.AddButton("Cancel", func() {
		a.closeModal(pageForm)
		if back != nil {
			back()
		}
	})
	a.showFormModalSized(newWorktreeTitle, form, 72, 7)
}

// showWorktreeDraft lists what is taken so far, the cursor on the at-th.
func (a *App) showWorktreeDraft(d *worktreeDraft, at int) {
	// The draft is the bottom of its own stack: the dialogs it opens come
	// back to it as it is now, never to an older copy of it.
	a.returnTo = nil
	rows := make([][]string, len(d.members))
	for i, m := range d.members {
		pr := m.choice.project
		note := ""
		if !a.diskOf(pr.Instance, pr.PathWithNamespace).Cloned {
			note = tag(colMuted) + "cloned first" + tagEnd
		}
		rows[i] = []string{esc(pr.PathWithNamespace), esc(m.branch), note}
	}
	header, labels := pickTable([]string{"REPOSITORY", "BRANCH", ""}, rows)
	var items []pickItem
	for i, m := range d.members {
		items = append(items, pickItem{Label: labels[i], Data: m})
	}
	if len(items) == 0 {
		header = ""
		items = []pickItem{{Label: tag(colMuted) + "No repository yet - a adds one." + tagEnd, Rule: true}}
	}
	index := func(it pickItem) int {
		m, ok := it.Data.(draftMember)
		if !ok {
			return -1
		}
		return slices.IndexFunc(d.members, func(o draftMember) bool {
			return o.choice.project.Instance == m.choice.project.Instance && o.choice.project.PathWithNamespace == m.choice.project.PathWithNamespace
		})
	}
	again := func(at int) func() { return func() { a.showWorktreeDraft(d, at) } }
	keys := []pickKey{
		{keys: "a", hint: "add", name: "Add Repository…", empty: true,
			about: "Find a repository of yours and pick its branch. One not cloned yet is cloned when the worktree is made, its main clone on the default branch.",
			run:   func(pickItem) { a.addToDraft(d) }},
		{keys: "x", hint: "remove", name: "Remove Repository", about: "Leave it out of the worktree; nothing is made before c.",
			run: func(it pickItem) {
				i := index(it)
				if i >= 0 {
					d.members = slices.Delete(d.members, i, i+1)
				}
				a.showWorktreeDraft(d, max(0, i-1))
			}},
		{keys: "r", hint: "rename", name: "Rename…", about: "Call the folder something else.", empty: true,
			run: func(it pickItem) { a.askFolderName(d, "Rename", again(index(it)), again(index(it))) }},
		{keys: "c", hint: "create", name: "Create Worktree", empty: true,
			about: "Make the folder: every repository cloned and fetched, then checked out on its branch - all of them, or none.",
			run:   func(pickItem) { a.createFromDraft(d) }},
	}
	title := fmt.Sprintf("%s · %s · %d repositories", newWorktreeTitle, d.name, len(d.members))
	a.showPickerWith(title, items, pickerOptions{start: at, header: header, keys: keys, pack: true,
		enterName: "Change Branch…", enterAbout: "Pick another branch of the repository.", enterHint: "branch",
		cancel: func() { a.discardDraft(d) }},
		func(it pickItem) {
			if i := index(it); i >= 0 {
				a.pickDraftBranch(d, i, d.members[i].choice, again(i))
			}
		})
}

// discardDraft asks before throwing away what was put together; a draft of
// nothing goes at once.
func (a *App) discardDraft(d *worktreeDraft) {
	if len(d.members) == 0 {
		return
	}
	body := fmt.Sprintf("Discard %s and the %d repositories picked for it?\n\nNothing was made yet.", esc(d.name), len(d.members))
	a.confirmChoicesBack("Discard", body, nil, []choice{{"Discard", func() {}}}, func() { a.showWorktreeDraft(d, 0) })
}

// addToDraft searches the repositories not taken yet; the one picked goes
// on to its branches.
func (a *App) addToDraft(d *worktreeDraft) {
	in := map[projectKey]bool{}
	for _, m := range d.members {
		pr := m.choice.project
		in[projectKey{pr.Instance, pr.PathWithNamespace}] = true
	}
	items := a.memberPicks(in)
	back := func() { a.showWorktreeDraft(d, len(d.members)-1) }
	if len(items) == 0 {
		back()
		a.flash("every repository is in " + d.name + " already")
		return
	}
	// The filter is typed into at once, the user asked for it: a repository
	// is looked for by name among many.
	a.showPickerWith(newWorktreeTitle+" · "+d.name+" · add a repository", items,
		pickerOptions{filter: true, query: d.query, back: back, searched: func(q string) { d.query = q }},
		func(it pickItem) { a.loadDraftMember(d, it.Data.(forge.Project)) })
}

// loadDraftMember reads the branches of the repository taken in, then asks
// which one.
func (a *App) loadDraftMember(d *worktreeDraft, pr forge.Project) {
	// A failure, or giving up the wait, goes back to the search.
	a.leaveReturn("", func() { a.addToDraft(d) }, nil)
	if a.client(pr.Instance) == nil {
		a.errorf("%s has no token - set one in "+settingsTab, a.instanceLabel(pr.Instance))
		return
	}
	var c groupChoice
	a.loadThen("Loading branches of "+pr.PathWithNamespace, func(func(string)) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		var err error
		c, err = a.groupChoiceFor(ctx, pr, "")
		return "", err
	}, func(string) {
		d.query = ""
		a.pickDraftBranch(d, len(d.members), c, func() { a.addToDraft(d) })
	})
}

// draftBranchOut says why a branch cannot be checked out in the folder: git
// checks a branch out once, and the main clone or a worktree may have it -
// or, for a repository not cloned yet, will: its first clone checks the
// default branch out.
func (a *App) draftBranchOut(c groupChoice, branch string) string {
	pr := c.project
	switch {
	case c.current == branch:
		return "out in the clone"
	case c.worktrees[branch]:
		return "out in a worktree"
	case !a.diskOf(pr.Instance, pr.PathWithNamespace).Cloned && branch == c.branches[0]:
		return "the clone takes it"
	}
	return ""
}

// pickDraftBranch searches the repository's branches, and puts the one
// picked as its at-th member: a new one at the end, or one changed. back is
// where Esc goes.
func (a *App) pickDraftBranch(d *worktreeDraft, at int, c groupChoice, back func()) {
	items := make([]pickItem, len(c.branches))
	start := 0
	for i, b := range c.branches {
		var sub []string
		if i == 0 {
			sub = append(sub, "default")
		}
		if why := a.draftBranchOut(c, b); why != "" {
			sub = append(sub, why)
		}
		items[i] = pickItem{Label: esc(b), Sub: strings.Join(sub, " · "), Data: b}
		if at < len(d.members) && d.members[at].branch == b {
			start = i
		}
	}
	pr := c.project
	a.showPickerWith(newWorktreeTitle+" · "+d.name+" · branch of "+pr.PathWithNamespace, items,
		pickerOptions{filter: true, start: start, back: back},
		func(it pickItem) {
			branch := it.Data.(string)
			if why := a.draftBranchOut(c, branch); why != "" {
				a.pickDraftBranch(d, at, c, back)
				a.flash(fmt.Sprintf("%s: %s is %s, and git checks a branch out only once - pick another", pr.PathWithNamespace, branch, why))
				return
			}
			m := draftMember{choice: c, branch: branch}
			if at < len(d.members) {
				d.members[at] = m
			} else {
				d.members = append(d.members, m)
			}
			a.showWorktreeDraft(d, at)
		})
}

// createFromDraft makes the folder, each repository on the branch picked
// for it: the grouped worktree Ctrl-W makes, with no branch of its own.
func (a *App) createFromDraft(d *worktreeDraft) {
	if len(d.members) == 0 {
		a.showWorktreeDraft(d, 0)
		a.flash("add a repository first - a finds one")
		return
	}
	dir := filepath.Join(workspace.GroupsRoot(a.cfg.Root()), d.name)
	if _, err := os.Stat(dir); err == nil {
		a.showWorktreeDraft(d, 0)
		a.flash(tildePath(dir) + " already exists - r gives the folder another name")
		return
	}
	paths := make([]string, len(d.members))
	projects := make([]forge.Project, len(d.members))
	for i, m := range d.members {
		projects[i] = m.choice.project
		paths[i] = projects[i].PathWithNamespace
	}
	dirs := workspace.MemberDirNames(paths)
	plan := workspace.Group{Name: d.name, Created: time.Now()}
	for i, m := range d.members {
		plan.Members = append(plan.Members, workspace.GroupMember{Instance: projects[i].Instance,
			Project: paths[i], Dir: dirs[i], Branch: m.branch})
	}
	// Refused - a branch out somewhere after all - the log goes back to the
	// draft, to be put right.
	a.leaveReturn("", func() { a.showWorktreeDraft(d, 0) }, nil)
	a.createGroupWorktree(dir, plan, projects)
}

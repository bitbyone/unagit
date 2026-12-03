package ui

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/rivo/tview"

	"github.com/tobola/unagit/internal/forge"
)

// detailBuf builds the text of the right hand column.
type detailBuf struct{ b strings.Builder }

func (d *detailBuf) raw(s string)   { d.b.WriteString(s) }
func (d *detailBuf) blank()         { d.b.WriteString("\n") }
func (d *detailBuf) String() string { return d.b.String() }

func (d *detailBuf) title(s string) {
	d.raw(tag(colAccent) + "[::b]" + tview.Escape(s) + "[::-]" + tagEnd + "\n")
}

func (d *detailBuf) sub(s string) {
	if s == "" {
		return
	}
	d.raw(tag(colMuted) + tview.Escape(s) + tagEnd + "\n")
}

func (d *detailBuf) section(s string) {
	d.blank()
	d.raw(tag(colWarn) + "[::b]" + strings.ToUpper(s) + "[::-]" + tagEnd + "\n")
}

// kv prints an aligned label/value pair.
func (d *detailBuf) kv(k, v string) {
	if strings.TrimSpace(v) == "" {
		return
	}
	d.raw(fmt.Sprintf("%s%-13s%s %s\n", tag(colDim), k, tagEnd, v))
}

func (d *detailBuf) text(s string) {
	for _, line := range strings.Split(strings.TrimRight(s, "\n"), "\n") {
		d.raw("  " + tag(colText) + tview.Escape(line) + tagEnd + "\n")
	}
}

// markdown renders a comment or a description with its formatting intact.
func (d *detailBuf) markdown(s string) {
	if out := renderMarkdown(s, "  "); out != "" {
		d.raw(out + "\n")
	}
}

func esc(s string) string { return tview.Escape(s) }

// ---------------------------------------------------------------- helpers

func absTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Local().Format("2006-01-02 15:04")
}

func when(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return fmt.Sprintf("%s %s(%s)%s", humanAge(t), tag(colDim), absTime(t), tagEnd)
}

func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

// pipelineColor maps a GitLab pipeline status onto the palette.
func pipelineMark(status string) string {
	c := colMuted
	switch status {
	case "success":
		c = colOn
	case "failed":
		c = colBad
	case "running", "pending", "created", "waiting_for_resource", "preparing":
		c = colWarn
	case "canceled", "skipped", "manual", "scheduled":
		c = colDim
	}
	return tag(c) + glyphDot + tagEnd + " " + status
}

func users(list []forge.User) string {
	if len(list) == 0 {
		return ""
	}
	names := make([]string, 0, len(list))
	for _, u := range list {
		names = append(names, personName(u))
	}
	return esc(strings.Join(names, ", "))
}

func commitLines(d *detailBuf, commits []forge.Commit) {
	for _, c := range commits {
		d.raw(fmt.Sprintf("  %s%-8s%s %s%s%s\n",
			tag(colAccent), c.ShortID, tagEnd,
			tag(colText), esc(trim(c.Title, 60)), tagEnd))
		d.raw(fmt.Sprintf("           %s%s · %s%s\n",
			tag(colDim), esc(c.AuthorName), humanAge(c.CommittedDate), tagEnd))
	}
}

func trim(s string, n int) string {
	s = strings.TrimSpace(strings.SplitN(s, "\n", 2)[0])
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

// ------------------------------------------------------- project detail

// showProjectDetail loads everything the API offers about a project and
// renders it in the right hand column.
func (a *App) showProjectDetail(pr forge.Project, focus bool) {
	p := a.projectsPane
	p.detailSeq++
	seq := p.detailSeq
	p.openDetail(pr.PathWithNamespace, a.projectSkeleton(pr), focus)

	client := a.client(pr.Instance)
	if client == nil {
		p.setDetail(pr.PathWithNamespace,
			a.renderProject(pr, nil, nil, nil, nil, wtFacts{}, []string{
				a.instanceLabel(pr.Instance) + " has no token yet - set one in " + settingsTab}))
		return
	}

	a.waitText(p.detail, func() string { return a.projectSkeleton(pr) })
	job := a.startJob("reading repository details")
	// The clone is read here, on the event loop, and asked about out of it.
	info := a.disk[projectKey{pr.Instance, pr.PathWithNamespace}]
	clone := worktreeRow{Instance: pr.Instance, Path: pr.PathWithNamespace, Branch: info.Branch,
		Dir: a.projectDir(pr.Instance, pr.PathWithNamespace)}
	st := a.repoSync[projectKey{pr.Instance, pr.PathWithNamespace}]
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()

		var (
			wg       sync.WaitGroup
			mu       sync.Mutex
			detail   *forge.ProjectDetail
			commits  []forge.Commit
			langs    map[string]float64
			pipeline *forge.Pipeline
			problems []string
		)
		fail := func(what string, err error) {
			mu.Lock()
			problems = append(problems, what+": "+err.Error())
			mu.Unlock()
		}
		// The clone on disk, asked alongside the server.
		var facts wtFacts
		if info.Cloned {
			wg.Add(1)
			go func() {
				defer wg.Done()
				facts = a.gatherFacts(clone, st)
			}()
		}
		wg.Add(4)
		go func() {
			defer wg.Done()
			d, err := client.ProjectDetail(ctx, pr)
			if err != nil {
				fail("project", err)
				return
			}
			detail = d
		}()
		go func() {
			defer wg.Done()
			c, err := client.ProjectCommits(ctx, pr, pr.DefaultBranch, 5)
			if err != nil {
				fail("commits", err)
				return
			}
			commits = c
		}()
		go func() {
			defer wg.Done()
			l, err := client.ProjectLanguages(ctx, pr)
			if err != nil {
				fail("languages", err)
				return
			}
			langs = l
		}()
		go func() {
			defer wg.Done()
			pl, err := client.LatestPipeline(ctx, pr, pr.DefaultBranch)
			if err != nil {
				fail("pipelines", err)
				return
			}
			pipeline = pl
		}()
		wg.Wait()

		a.tv.QueueUpdateDraw(func() {
			a.endJob(job)
			if p.detailSeq != seq {
				return // the user moved on
			}
			p.setDetail(pr.PathWithNamespace, a.renderProject(pr, detail, commits, langs, pipeline, facts, problems))
		})
	}()
}

func (a *App) projectSkeleton(pr forge.Project) string {
	d := &detailBuf{}
	d.title(pr.PathWithNamespace)
	d.sub(pr.Description)
	a.tagsLine(d, pr)
	a.chezmoiLine(d, pr)
	a.descriptionSection(d, pr.Instance, pr.PathWithNamespace)
	d.blank()
	d.raw(a.loadingLine("Loading repository details…") + "\n")
	return d.String()
}

func (a *App) renderProject(pr forge.Project, det *forge.ProjectDetail, commits []forge.Commit,
	langs map[string]float64, pipeline *forge.Pipeline, facts wtFacts, problems []string) string {

	d := &detailBuf{}
	d.title(pr.PathWithNamespace)
	if det != nil && det.Description != "" {
		d.sub(det.Description)
	} else {
		d.sub(pr.Description)
	}
	a.tagsLine(d, pr)
	a.chezmoiLine(d, pr)
	a.descriptionSection(d, pr.Instance, pr.PathWithNamespace)

	// What is on disk comes first: it is what changes while you look.
	if key := (projectKey{pr.Instance, pr.PathWithNamespace}); a.disk[key].Cloned {
		d.section("On disk")
		d.kv("Directory", esc(tildePath(a.projectDir(pr.Instance, pr.PathWithNamespace))))
		d.kv("Branch", tag(colBranch)+esc(a.disk[key].Branch)+tagEnd)
		d.kv("Remote", a.syncSentence(key))
		if facts.loaded {
			d.kv("State", stateLine(facts))
			d.kv("HEAD", esc(facts.head))
		}
		// The latest commits come from the server further down.
		if facts.onto == "" {
			facts.own = nil
		}
		writeFacts(d, a.repoSync[key], facts)
	}

	d.section("Project")
	if a.multiInstance() {
		d.kv("Server", esc(a.instanceLabel(pr.Instance)))
	}
	if det != nil {
		d.kv("Visibility", esc(det.Visibility))
		d.kv("Default", esc(det.DefaultBranch))
		d.kv("Created", when(det.CreatedAt))
		d.kv("Activity", when(det.LastActivityAt))
		d.kv("Stars", fmt.Sprintf("%d", det.StarCount))
		d.kv("Forks", fmt.Sprintf("%d", det.ForksCount))
		d.kv("Open issues", fmt.Sprintf("%d", det.OpenIssuesCount))
		d.kv("Merge method", esc(det.MergeMethod))
		d.kv("License", esc(det.License))
		if len(det.Topics) > 0 {
			d.kv("Topics", esc(strings.Join(det.Topics, ", ")))
		}
		if det.CommitCount > 0 {
			d.kv("Commits", fmt.Sprintf("%d", det.CommitCount))
		}
		if det.RepositorySize > 0 {
			d.kv("Repo size", humanBytes(det.RepositorySize))
		}
		d.kv("Forked from", esc(det.ForkedFrom))
		if det.Archived {
			d.kv("Archived", tag(colWarn)+"yes"+tagEnd)
		}
		if det.EmptyRepo {
			d.kv("Repository", tag(colWarn)+"empty"+tagEnd)
		}
		d.kv("URL", tag(colDim)+esc(det.WebURL)+tagEnd)
	} else {
		d.kv("Default", esc(pr.DefaultBranch))
		d.kv("Activity", when(pr.LastActivityAt))
		d.kv("URL", tag(colDim)+esc(pr.WebURL)+tagEnd)
	}

	if len(langs) > 0 {
		d.section("Languages")
		type lang struct {
			name string
			pct  float64
		}
		list := make([]lang, 0, len(langs))
		for n, v := range langs {
			list = append(list, lang{n, v})
		}
		sort.Slice(list, func(i, j int) bool { return list[i].pct > list[j].pct })
		for _, l := range list {
			bars := int(l.pct/5 + 0.5)
			if bars == 0 && l.pct > 0 {
				bars = 1
			}
			d.raw(fmt.Sprintf("  %s%-14s%s %s%-20s%s %s%.1f%%%s\n",
				tag(colText), esc(trim(l.name, 14)), tagEnd,
				tag(colAccent), strings.Repeat(glyphBar, bars), tagEnd,
				tag(colDim), l.pct, tagEnd))
		}
	}

	if pipeline != nil {
		d.section("Latest pipeline")
		d.raw("  " + pipelineMark(pipeline.Status) + tag(colDim) + "  " + esc(pipeline.Ref) +
			" · " + humanAge(pipeline.UpdatedAt) + tagEnd + "\n")
	}

	if len(commits) > 0 {
		d.section(fmt.Sprintf("Recent commits (%d)", len(commits)))
		commitLines(d, commits)
	}

	// Open merge requests already known from the index.
	var open []forge.MergeRequest
	for _, mr := range a.mrs {
		if mr.Instance == pr.Instance && a.projectPathOfMR(mr) == pr.PathWithNamespace {
			open = append(open, mr)
		}
	}
	if len(open) > 0 {
		d.section(fmt.Sprintf("Open merge requests (%d)", len(open)))
		for i, mr := range open {
			if i == 8 {
				d.raw(fmt.Sprintf("  %s… %d more%s\n", tag(colDim), len(open)-i, tagEnd))
				break
			}
			d.raw(fmt.Sprintf("  %s!%-5d%s %s%s%s %s%s%s\n",
				tag(colWarn), mr.IID, tagEnd,
				tag(colText), esc(trim(mr.Title, 46)), tagEnd,
				tag(colDim), esc(personName(a.named(mr.Instance, mr.Author))), tagEnd))
		}
	}

	d.section("On disk")
	info := a.diskOf(pr.Instance, pr.PathWithNamespace)
	if info.Cloned {
		d.kv("Clone", tag(colOn)+glyphDot+tagEnd+" "+esc(a.projectDir(pr.Instance, pr.PathWithNamespace)))
		d.kv("Branch", esc(info.Branch))
		d.kv("Commits as", a.identityLine(pr.Instance, pr.PathWithNamespace))
	} else {
		d.kv("Planned path", tag(colDim)+esc(a.projectDir(pr.Instance, pr.PathWithNamespace))+tagEnd)
		d.kv("Clone", tag(colDim)+glyphRing+" not cloned ("+a.keyName(scopeRepositories, "clone", "C", "Clone")+" clones, "+a.keyName(scopeRepositories, "open", "o", "Open")+" clones and opens)"+tagEnd)
	}
	if n := len(info.MRs); n > 0 {
		d.kv("Worktrees", fmt.Sprintf("%d merge request worktree(s)", n))
	}

	if len(problems) > 0 {
		d.section("Could not load")
		for _, p := range problems {
			d.raw("  " + tag(colBad) + esc(p) + tagEnd + "\n")
		}
	}
	return d.String()
}

// ------------------------------------------------- merge request detail

// showMRDetail always fetches fresh data: a merge request under review changes
// while you look at it.
func (a *App) showMRDetail(mr forge.MergeRequest, focus bool) {
	p := a.mrsPane
	path := a.projectPathOfMR(mr)
	title := fmt.Sprintf("%s !%d", path, mr.IID)

	p.detailSeq++
	seq := p.detailSeq

	p.openDetail(title, a.mrSkeleton(mr, path), focus)

	client := a.client(mr.Instance)
	if client == nil {
		p.setDetail(title, a.renderMR(mr, path, nil, nil, nil, 0, nil, []string{
			a.instanceLabel(mr.Instance) + " has no token yet - set one in " + settingsTab}, 0))
		return
	}

	a.waitText(p.detail, func() string { return a.mrSkeleton(mr, path) })
	job := a.startJob("reading merge request details")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()

		var (
			wg          sync.WaitGroup
			mu          sync.Mutex
			detail      *forge.MergeRequestDetail
			notes       []forge.Note
			commits     []forge.Commit
			commitCount int
			approvals   *forge.Approvals
			problems    []string
		)
		fail := func(what string, err error) {
			mu.Lock()
			problems = append(problems, what+": "+err.Error())
			mu.Unlock()
		}
		wg.Add(3)
		go func() {
			defer wg.Done()
			d, err := client.MergeRequestDetail(ctx, mr)
			if err != nil {
				fail("merge request", err)
				return
			}
			detail = d
		}()
		go func() {
			defer wg.Done()
			n, err := client.MergeRequestNotes(ctx, mr, 50)
			if err != nil {
				fail("comments", err)
				return
			}
			notes = n
		}()
		go func() {
			defer wg.Done()
			c, n, err := client.MergeRequestCommits(ctx, mr, 10)
			if err != nil {
				fail("commits", err)
				return
			}
			commits, commitCount = c, n
		}()
		// Approvals are a paid feature on some tiers; a failure is not worth
		// reporting.
		approvals, _ = client.MergeRequestApprovals(ctx, mr)
		wg.Wait()

		a.tv.QueueUpdateDraw(func() {
			a.endJob(job)
			if p.detailSeq != seq {
				return
			}
			p.setDetailFunc(title, func(width int) string {
				return a.renderMR(mr, path, detail, notes, commits, commitCount, approvals, problems, width)
			})
			// The detail is as fresh as the server, so the row should be too, its
			// time included. The order is not: this runs while the cursor is
			// moving, so a row that jumped would carry the cursor away. It moves
			// on r, or when the request is opened.
			if detail != nil {
				a.applyMRUpdate(withDetail(mr, detail), false, true)
			}
		})
	}()
}

func (a *App) mrSkeleton(mr forge.MergeRequest, path string) string {
	d := &detailBuf{}
	d.title(fmt.Sprintf("!%d  %s", mr.IID, mr.Title))
	d.sub(path)
	d.blank()
	d.raw(a.loadingLine("Loading merge request details…") + "\n")
	return d.String()
}

func (a *App) renderMR(mr forge.MergeRequest, path string, det *forge.MergeRequestDetail,
	notes []forge.Note, commits []forge.Commit, commitCount int, approvals *forge.Approvals,
	problems []string, width int) string {

	d := &detailBuf{}
	title := mr.Title
	if det != nil {
		title = det.Title
	}
	head := fmt.Sprintf("!%d  %s", mr.IID, title)
	if (det != nil && det.Draft) || mr.Draft {
		head += "  [draft]"
	}
	d.title(head)
	d.sub(path)
	d.raw(fmt.Sprintf("%s%s → %s%s\n", tag(colAccent), esc(mr.SourceBranch), esc(mr.TargetBranch), tagEnd))

	d.section("Merge request")
	if a.multiInstance() {
		d.kv("Server", esc(a.instanceLabel(mr.Instance)))
	}
	who := a.named(mr.Instance, mr.Author)
	if det != nil && det.Author.Username != "" {
		who = a.named(mr.Instance, det.Author)
	}
	author := esc(personName(who))
	if who.Name != "" && who.Name != who.Username {
		author += tag(colDim) + " (" + esc(who.Username) + ")" + tagEnd
	}
	d.kv("Author", author)
	if det != nil {
		d.kv("Created", when(det.CreatedAt))
		d.kv("Updated", when(det.UpdatedAt))
		d.kv("Reviewers", users(a.namedAll(mr.Instance, det.Reviewers)))
		d.kv("Assignees", users(a.namedAll(mr.Instance, det.Assignees)))
		if len(det.Labels) > 0 {
			pills, _ := a.labelPills(a.colouredLabels(mr.Instance, det.Labels), math.MaxInt, behindList)
			d.kv("Labels", pills)
		}
		d.kv("Milestone", esc(det.Milestone))
		status := det.MergeStatus
		if det.HasConflicts {
			status = tag(colBad) + "conflicts" + tagEnd + tag(colDim) + " (" + esc(status) + ")" + tagEnd
		} else {
			status = esc(status)
		}
		d.kv("Merge status", status)
		if !det.BlockingDiscussionsResolved {
			d.kv("Discussions", tag(colWarn)+"unresolved threads block the merge"+tagEnd)
		}
		if det.Pipeline != nil {
			d.kv("Pipeline", pipelineMark(det.Pipeline.Status))
		}
		size := ""
		if commitCount > 0 {
			size = fmt.Sprintf("%d commit(s)", commitCount)
		}
		if det.ChangesCount != "" {
			if size != "" {
				size += tag(colDim) + " · " + tagEnd
			}
			size += esc(det.ChangesCount) + " file(s)"
		}
		if det.DivergedCommitsCount > 0 {
			size += fmt.Sprintf("%s · %d behind %s%s",
				tag(colWarn), det.DivergedCommitsCount, esc(det.TargetBranch), tagEnd)
		}
		d.kv("Size", size)
		// The same words as COM, spelled out, in its colours.
		comments := tag(role("comments.all")) + fmt.Sprintf("%d in total", det.UserNotesCount) + tagEnd
		if mr.UnresolvedKnown {
			comments += tag(colDim) + " · " + tagEnd +
				tag(role("comments.resolved")) + counted(mr.Resolved, "resolved thread", "resolved threads") + tagEnd +
				tag(colDim) + " · " + tagEnd +
				tag(role("comments.unresolved")) + fmt.Sprintf("%d unresolved", mr.Unresolved) + tagEnd
		}
		d.kv("Comments", comments)
		if det.Upvotes+det.Downvotes > 0 {
			d.kv("Votes", fmt.Sprintf("+%d / -%d", det.Upvotes, det.Downvotes))
		}
		if det.TasksTotal > 0 {
			d.kv("Tasks", fmt.Sprintf("%d/%d done", det.TasksDone, det.TasksTotal))
		}
	} else {
		d.kv("Updated", when(mr.UpdatedAt))
	}
	if approvals != nil {
		text := fmt.Sprintf("%d", len(approvals.ApprovedBy))
		if approvals.Required > 0 {
			text = fmt.Sprintf("%d of %d", len(approvals.ApprovedBy), approvals.Required)
		}
		if len(approvals.ApprovedBy) > 0 {
			text += tag(colDim) + " · " + esc(strings.Join(approvals.ApprovedBy, ", ")) + tagEnd
		}
		d.kv("Approvals", text)
	}
	if det != nil {
		d.kv("URL", tag(colDim)+esc(det.WebURL)+tagEnd)
	}

	if det != nil && strings.TrimSpace(det.Description) != "" {
		d.section("Description")
		d.markdown(det.Description)
	}

	if len(commits) > 0 {
		heading := fmt.Sprintf("Commits (%d)", len(commits))
		if commitCount > len(commits) {
			heading = fmt.Sprintf("Commits (%d of %d)", len(commits), commitCount)
		}
		d.section(heading)
		commitLines(d, commits)
	}

	// Only real comments; the system notes are bookkeeping noise. The detail
	// column shows the three newest, the whole conversation lives behind c.
	var human []forge.Note
	for _, n := range a.namedNotes(mr.Instance, notes) {
		if !n.System && strings.TrimSpace(n.Body) != "" {
			human = append(human, n)
		}
	}
	if len(human) > 0 {
		// The newest conversations, whole, until three comments are on show.
		const shown = 3
		total := len(human)
		if det != nil && det.UserNotesCount > total {
			total = det.UserNotesCount
		}
		threads := groupIntoThreads(human)
		var picked [][]forge.Note
		count := 0
		for i := len(threads) - 1; i >= 0 && count < shown; i-- {
			picked = append([][]forge.Note{threads[i]}, picked...)
			count += len(threads[i])
		}
		heading := fmt.Sprintf("Comments (%d)", total)
		if count < total {
			heading = fmt.Sprintf("Comments (%d newest of %d)", count, total)
		}
		d.section(heading)
		if width <= 0 {
			width = defaultBubbleWidth
		}
		for _, thread := range picked {
			d.raw(renderBubbles(threadBubbles(thread, true), width) + "\n\n")
		}
		if count < total {
			d.raw(fmt.Sprintf("%s… %d more · press c to read them all%s\n", tag(colDim), total-count, tagEnd))
		}
	}

	d.section("On disk")
	disk := a.diskOf(mr.Instance, path).MRs[mr.IID]
	if disk.Branch {
		d.kv("Branch", tag(colOn)+glyphDiskBranch+tagEnd+" "+esc(a.mrDir(mr.Instance, path, mr.IID, mr.SourceBranch)))
	} else {
		d.kv("Branch", tag(colDim)+glyphDiskNone+" "+a.keyName(scopeMergeRequests, "open", "o", "Open")+" checks the branch out and opens the editor"+tagEnd)
	}
	if disk.Review {
		d.kv("Review", tag(colOn)+glyphDiskReview+tagEnd+" "+esc(a.reviewDir(mr.Instance, path, mr.IID, mr.SourceBranch)))
	} else {
		d.kv("Review", tag(colDim)+glyphDiskNone+" "+a.keyName(scopeMergeRequests, "review", "Ctrl-R", "Review")+" opens the change as pending edits to diff through"+tagEnd)
	}

	if len(problems) > 0 {
		d.section("Could not load")
		for _, p := range problems {
			d.raw("  " + tag(colBad) + esc(p) + tagEnd + "\n")
		}
	}
	return d.String()
}

// trimBody shortens a very long comment so one chatty thread cannot push
// everything else out of view.
func trimBody(s string) string {
	s = strings.ReplaceAll(strings.TrimSpace(s), "\r\n", "\n")
	lines := strings.Split(s, "\n")
	if len(lines) > 12 {
		lines = append(lines[:12], "…")
	}
	return strings.Join(lines, "\n")
}

// Package forge is the common language unagit speaks about hosted git.
//
// GitLab and GitHub differ in naming and in shape; everything above this
// package sees one vocabulary. Pull requests are merge requests throughout,
// and a GitHub organisation is a group.
package forge

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// ErrNotSupported is what a provider returns for something the forge's API
// cannot do, so a caller can tell "not possible here" from a failure.
var ErrNotSupported = errors.New("not supported by this forge")

// ErrHeadMoved is what Merge returns when commits were pushed after the head
// it was told to merge.
var ErrHeadMoved = errors.New("the merge request has new commits - refresh it and look again")

// ErrMergeRequestExists is what CreateMergeRequest returns, wrapped in a message
// that names the request when the forge said which, when an open merge request
// already exists for that source branch.
var ErrMergeRequestExists = errors.New("a merge request is already open for this branch")

// Kinds of forge unagit can talk to.
const (
	KindGitLab = "gitlab"
	KindGitHub = "github"
)

// Group is a GitLab group or subgroup, or a GitHub organisation or user
// account.
type Group struct {
	ID       int    `json:"id"`
	ParentID int    `json:"parent_id"`
	Name     string `json:"name"`
	Path     string `json:"path"`
	FullPath string `json:"full_path"`
	FullName string `json:"full_name"`
	WebURL   string `json:"web_url"`
	// Instance is filled in by unagit: which server this came from.
	Instance string `json:"instance,omitempty"`
}

// PersonalGroupID is the ID of the group that stands for the user's own
// account or namespace: GitHub's account, GitLab's personal namespace,
// which neither lists among its groups or organisations.
const PersonalGroupID = -1

// Personal says the group is the user's own namespace.
func (g Group) Personal() bool { return g.ID == PersonalGroupID }

// Project is a repository.
type Project struct {
	ID                int       `json:"id"`
	Name              string    `json:"name"`
	PathWithNamespace string    `json:"path_with_namespace"`
	Description       string    `json:"description"`
	DefaultBranch     string    `json:"default_branch"`
	HTTPURLToRepo     string    `json:"http_url_to_repo"`
	SSHURLToRepo      string    `json:"ssh_url_to_repo"`
	WebURL            string    `json:"web_url"`
	Archived          bool      `json:"archived"`
	Visibility        string    `json:"visibility"`
	LastActivityAt    time.Time `json:"last_activity_at"`
	Instance          string    `json:"instance,omitempty"`
	// Starred is a repository the user starred and cloned from the list of
	// stars, not one of the groups they chose; Stars and Language describe
	// it there.
	Starred  bool   `json:"starred,omitempty"`
	Stars    int    `json:"stars,omitempty"`
	Language string `json:"language,omitempty"`
}

// ProjectDetail is everything worth showing about a repository.
type ProjectDetail struct {
	Project
	CreatedAt       time.Time `json:"created_at"`
	StarCount       int       `json:"star_count"`
	ForksCount      int       `json:"forks_count"`
	OpenIssuesCount int       `json:"open_issues_count"`
	Topics          []string  `json:"topics"`
	EmptyRepo       bool      `json:"empty_repo"`
	MergeMethod     string    `json:"merge_method"`
	ForkedFrom      string    `json:"forked_from"`
	License         string    `json:"license"`
	CommitCount     int64     `json:"commit_count"`
	RepositorySize  int64     `json:"repository_size"`
}

// MergeRequest is a merge request or a pull request.
type MergeRequest struct {
	ID              int       `json:"id"`
	IID             int       `json:"iid"`
	Title           string    `json:"title"`
	State           string    `json:"state"`
	Draft           bool      `json:"draft"`
	SourceBranch    string    `json:"source_branch"`
	TargetBranch    string    `json:"target_branch"`
	WebURL          string    `json:"web_url"`
	ProjectID       int       `json:"project_id"`
	SourceProjectID int       `json:"source_project_id"`
	TargetProjectID int       `json:"target_project_id"`
	UpdatedAt       time.Time `json:"updated_at"`
	Author          User      `json:"author"`
	// SHA is the head commit; Reviewers and Assignees who it is asked of.
	SHA       string `json:"sha,omitempty"`
	Reviewers []User `json:"reviewers,omitempty"`
	Assignees []User `json:"assignees,omitempty"`
	// Pipeline is the status of the head's latest pipeline, "" for none.
	// The listings do not carry it, nor the approvals and the threads not
	// resolved; unagit asks for them on refresh. Unresolved and Resolved -
	// threads still to resolve and threads resolved - mean something only
	// where UnresolvedKnown says the forge could tell.
	Pipeline          string   `json:"pipeline,omitempty"`
	ApprovedBy        []string `json:"approved_by,omitempty"`
	ApprovalsRequired int      `json:"approvals_required,omitempty"`
	Unresolved        int      `json:"unresolved,omitempty"`
	Resolved          int      `json:"resolved,omitempty"`
	UnresolvedKnown   bool     `json:"unresolved_known,omitempty"`
	// Comments is how many people have said something. GitLab reports it on
	// the listing; GitHub only on a single merge request, so there it stays
	// zero until the detail is opened.
	Comments int `json:"comments,omitempty"`
	// Labels are the forge's own labels on it - GitLab's, GitHub's - with
	// the colours the forge gives them.
	Labels []Label `json:"labels,omitempty"`
	// ProjectPath and Instance are filled in by unagit, not by the server.
	ProjectPath string `json:"project_path,omitempty"`
	Instance    string `json:"instance,omitempty"`
}

// WatchRef names what a watch follows, for Fingerprints: a merge request
// of a project (IID), or a branch of it.
type WatchRef struct {
	Project Project
	IID     int
	Branch  string
}

// Label is a label of the forge's, put on merge requests: its name, its
// colour as "#rrggbb" ("" when the forge gave none), and what it is for.
type Label struct {
	Name        string `json:"name"`
	Color       string `json:"color,omitempty"`
	Description string `json:"description,omitempty"`
}

// UnmarshalJSON takes a label as an object or as its bare name: GitLab
// sends names alone unless asked for the details, and a merge request
// decoded from any of its answers must not fail on that.
func (l *Label) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '"' {
		*l = Label{}
		return json.Unmarshal(data, &l.Name)
	}
	type plain Label
	return json.Unmarshal(data, (*plain)(l))
}

// LabelNames is the names of labels, in their order.
func LabelNames(ls []Label) []string {
	out := make([]string, len(ls))
	for i, l := range ls {
		out[i] = l.Name
	}
	return out
}

// NewMergeRequest is what a merge request is created from.
type NewMergeRequest struct {
	Title        string
	Description  string
	SourceBranch string
	TargetBranch string
	// Draft opens it as a draft. RemoveSourceBranch and Squash are GitLab's
	// options; GitHub has no such fields on creation and ignores them.
	Draft              bool
	RemoveSourceBranch bool
	Squash             bool
}

// MergeOptions say how a merge request is merged.
type MergeOptions struct {
	// Squash makes one commit of the merge request's commits.
	Squash bool
	// RemoveSourceBranch deletes the source branch on the server once merged.
	// When the merge is left to the pipeline, GitHub leaves that to the
	// repository's own setting.
	RemoveSourceBranch bool
	// WhenPipelineSucceeds leaves the merge to the head's pipeline: it
	// happens once that passes, rather than now.
	WhenPipelineSucceeds bool
	// SHA is the head the user decided on.
	SHA string
}

// NewProject is what a repository is created from.
type NewProject struct {
	Name        string
	Description string
	// Visibility is VisibilityPrivate, VisibilityInternal or
	// VisibilityPublic; internal is GitLab's, and GitHub takes it as private.
	Visibility string
	// Readme, License and Gitignore make the first commit: a README, a
	// license by its key (mit, apache-2.0, ...) and a .gitignore by its
	// template name (Go, Node, ...). With none of them the repository is
	// created empty.
	Readme    bool
	License   string
	Gitignore string
	// DefaultBranch names the first branch; "" leaves it to the forge.
	DefaultBranch string
}

// Visibilities of a repository.
const (
	VisibilityPrivate  = "private"
	VisibilityInternal = "internal"
	VisibilityPublic   = "public"
)

// MergeRequestDetail is the full payload.
type MergeRequestDetail struct {
	MergeRequest
	Description                 string     `json:"description"`
	CreatedAt                   time.Time  `json:"created_at"`
	MergedAt                    *time.Time `json:"merged_at"`
	MergeStatus                 string     `json:"merge_status"`
	HasConflicts                bool       `json:"has_conflicts"`
	BlockingDiscussionsResolved bool       `json:"blocking_discussions_resolved"`
	ChangesCount                string     `json:"changes_count"`
	UserNotesCount              int        `json:"user_notes_count"`
	Upvotes                     int        `json:"upvotes"`
	Downvotes                   int        `json:"downvotes"`
	Assignees                   []User     `json:"assignees"`
	Reviewers                   []User     `json:"reviewers"`
	Milestone                   string     `json:"milestone"`
	Pipeline                    *Pipeline  `json:"pipeline"`
	TasksDone                   int        `json:"tasks_done"`
	TasksTotal                  int        `json:"tasks_total"`
	// DiffRefs are the commits the change is measured between. BaseSHA is the
	// merge base; when the forge does not hand it over, unagit works it out
	// from the repository instead.
	DiffRefs struct {
		BaseSHA string `json:"base_sha"`
		// StartSHA is GitLab's start of the diff, which a positioned comment
		// has to name; GitHub has no such thing and leaves it empty.
		StartSHA string `json:"start_sha"`
		HeadSHA  string `json:"head_sha"`
	} `json:"diff_refs"`
	DivergedCommitsCount int `json:"diverged_commits_count"`
}

// Commit is a repository commit.
type Commit struct {
	ID            string    `json:"id"`
	ShortID       string    `json:"short_id"`
	Title         string    `json:"title"`
	Message       string    `json:"message"`
	AuthorName    string    `json:"author_name"`
	CommittedDate time.Time `json:"committed_date"`
	WebURL        string    `json:"web_url"`
	// ParentIDs tells a merge commit, which has more than one.
	ParentIDs []string `json:"parent_ids"`
}

// Pipeline is a CI run: a GitLab pipeline or a GitHub combined status.
type Pipeline struct {
	ID        int       `json:"id"`
	ProjectID int       `json:"project_id,omitempty"`
	Status    string    `json:"status"`
	Ref       string    `json:"ref"`
	SHA       string    `json:"sha"`
	WebURL    string    `json:"web_url"`
	UpdatedAt time.Time `json:"updated_at"`
	CreatedAt time.Time `json:"created_at"`
	// Source is what started it: a push, a merge request, a schedule, by
	// hand ("web"); "" where the forge does not say.
	Source string `json:"source,omitempty"`
	// StartedAt is when it began to run, zero while it has not; User is
	// whom it was started by, nil where the forge does not say.
	StartedAt time.Time `json:"started_at"`
	User      *User     `json:"user,omitempty"`
	// Name and Number are a GitHub workflow run's: its workflow and which
	// run of it this is, "" and 0 on GitLab, where the ID says it all.
	Name   string `json:"name,omitempty"`
	Number int    `json:"number,omitempty"`
}

// PipelineQuery says whose pipelines to list: a merge request's, a
// branch's, or one commit's.
type PipelineQuery struct {
	MR  *MergeRequest
	Ref string
	SHA string
}

// FileChange is what a commit did to one file: lines added and deleted.
type FileChange struct {
	Path    string
	Added   int
	Deleted int
	// Binary is a file whose lines cannot be counted.
	Binary bool
}

// MarkRetried marks the jobs that were run again since: of the jobs with
// one name, all but the newest. The forges list the earlier attempts with
// the rest when asked to, and do not always say which they are.
func MarkRetried(jobs []Job) {
	newest := map[string]int64{}
	for _, j := range jobs {
		key := j.Stage + "\x00" + j.Name
		newest[key] = max(newest[key], j.ID)
	}
	for i, j := range jobs {
		jobs[i].Retried = j.ID != newest[j.Stage+"\x00"+j.Name]
	}
}

// Job is one step of a pipeline: a GitLab job, a GitHub check run. Status
// is in GitLab's words on both: success, failed, running, pending, canceled,
// skipped, manual.
type Job struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Stage    string  `json:"stage"`
	Status   string  `json:"status"`
	WebURL   string  `json:"web_url"`
	Duration float64 `json:"duration"`
	// Downstream is the pipeline a trigger job started - a GitLab bridge,
	// a child or another project's pipeline - nil for a job of its own.
	Downstream *Downstream `json:"downstream_pipeline,omitempty"`
	// Trigger is a job that starts another pipeline rather than running
	// anything itself; it has no log.
	Trigger bool `json:"trigger,omitempty"`
	// Retried is an earlier attempt of a job that was run again.
	Retried bool `json:"retried,omitempty"`
	// External is a job another tool reports to the forge - Atlantis's plan
	// and apply - rather than one the forge runs: it counts in the
	// pipeline's state, but has no log and cannot be run from here;
	// WebURL is that tool's page, empty where it gave none.
	External bool `json:"external,omitempty"`
	// StartedAt is when it began to run, zero while it has not; User is
	// whom it was started by - who pushed, or who ran it again - nil where
	// the forge does not say.
	StartedAt time.Time `json:"started_at"`
	User      *User     `json:"user,omitempty"`
}

// Downstream is the pipeline a trigger job started, and whose it is.
type Downstream struct {
	ID        int    `json:"id"`
	ProjectID int    `json:"project_id"`
	Status    string `json:"status"`
	WebURL    string `json:"web_url"`
}

// Note is a comment. Notes that share a Thread are one conversation, and the
// earliest of them is what it was started with.
type Note struct {
	// Orphaned means the location belongs to an old or deleted line.
	Orphaned   bool      `json:"orphaned,omitempty"`
	ID         int       `json:"id"`
	Thread     string    `json:"thread,omitempty"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
	System     bool      `json:"system"`
	Resolvable bool      `json:"resolvable"`
	Resolved   bool      `json:"resolved"`
	Author     User      `json:"author"`
	Path       string    `json:"path"`
	Line       int       `json:"line"`
	// URL links to the comment itself, when the forge says where it lives.
	URL string `json:"url,omitempty"`
	// Base and Head are the commits of the diff a comment on code was
	// written on, which an older version of the merge request's diff may
	// number differently from the latest; empty, the forge does not say.
	Base string `json:"base,omitempty"`
	Head string `json:"head,omitempty"`
	// OldPath is where the file was at Base, when it has moved since.
	OldPath string `json:"old_path,omitempty"`
	// From and To are the first and the last line a comment on code is
	// on, in the diff of Base and Head - the same line when it is on one.
	From LineRef `json:"from,omitempty"`
	To   LineRef `json:"to,omitempty"`
	// Changed is set on the note a forge adds to a thread when a later
	// version of the merge request changed the line it is on.
	Changed *LineChange `json:"changed,omitempty"`
}

// LineRef is a line of a diff by its numbers: Old on the side before,
// New on the side after, either 0 where the line has none - an added line
// has no Old, a deleted one no New.
type LineRef struct {
	Old int `json:"old,omitempty"`
	New int `json:"new,omitempty"`
}

// LineChange is a change a later version made to a commented line: the
// commits before and after it, and the line in their diff.
type LineChange struct {
	From, To string
	Line     LineRef
}

// FileDiff is one file of a merge request's diff: where it is, where it
// was before, and its hunks as a unified diff, without the file headers.
type FileDiff struct {
	OldPath, Path string
	Diff          string
}

// Approvals is the review state.
type Approvals struct {
	Required   int      `json:"required"`
	ApprovedBy []string `json:"approved_by"`
}

// Branch is a repository branch.
type Branch struct {
	Name          string    `json:"name"`
	Default       bool      `json:"default"`
	Protected     bool      `json:"protected"`
	CommitShortID string    `json:"commit_short_id"`
	CommitTitle   string    `json:"commit_title"`
	CommittedDate time.Time `json:"committed_date"`
}

// User is an account on the forge.
type User struct {
	Username string `json:"username"`
	Name     string `json:"name"`
}

// Provider is one server unagit can ask about projects and merge requests.
// Every call is safe to make concurrently.
type Provider interface {
	// Kind is KindGitLab or KindGitHub.
	Kind() string
	// CurrentUser verifies the token.
	CurrentUser(ctx context.Context) (*User, error)
	// UserName is the name an account goes by, "" when it has given none.
	// GitHub's lists carry only the login, and this fills the name in.
	UserName(ctx context.Context, username string) (string, error)
	// Groups lists everything the token can see: GitLab groups and subgroups,
	// or GitHub organisations plus the account itself.
	Groups(ctx context.Context) ([]Group, error)
	// GroupProjects lists the repositories of a group. includeSubgroups is
	// meaningless where there are no subgroups.
	GroupProjects(ctx context.Context, g Group, includeSubgroups bool) ([]Project, error)
	// GroupMergeRequests lists the open merge requests of a group.
	GroupMergeRequests(ctx context.Context, g Group, includeSubgroups bool) ([]MergeRequest, error)
	// StarredProjects lists the repositories the user has starred.
	StarredProjects(ctx context.Context) ([]Project, error)
	// SearchProjects is the repositories the account is a member of whose
	// name or path has the text, whichever group they are in - the best
	// few, for Find Repository…. The forges match words, not subsequences.
	SearchProjects(ctx context.Context, text string) ([]Project, error)
	// Readme is the README of a repository's default branch, as markdown,
	// "" when it has none.
	Readme(ctx context.Context, p Project) (string, error)
	// ProjectMergeRequests lists the open merge requests of one repository,
	// for a refresh that asks only about the repositories the list shows.
	ProjectMergeRequests(ctx context.Context, p Project) ([]MergeRequest, error)

	ProjectDetail(ctx context.Context, p Project) (*ProjectDetail, error)
	ProjectCommits(ctx context.Context, p Project, ref string, limit int) ([]Commit, error)
	ProjectLanguages(ctx context.Context, p Project) (map[string]float64, error)
	LatestPipeline(ctx context.Context, p Project, ref string) (*Pipeline, error)
	ProjectBranches(ctx context.Context, p Project) ([]Branch, error)
	// CommitURL is a commit's page on the server.
	CommitURL(p Project, sha string) string

	MergeRequestDetail(ctx context.Context, mr MergeRequest) (*MergeRequestDetail, error)
	// MergeRequestNotes returns all comments when limit is zero.
	MergeRequestNotes(ctx context.Context, mr MergeRequest, limit int) ([]Note, error)
	// MergeRequestDiffs is what the merge request changes, file by file:
	// what a comment on a line is read beside.
	MergeRequestDiffs(ctx context.Context, mr MergeRequest) ([]FileDiff, error)
	// FileAt is a file of the merge request's repository as it is at ref:
	// what the diff a comment was written on is worked out from, a version
	// at a time, however much of a large merge request's diff the forge
	// would send.
	FileAt(ctx context.Context, mr MergeRequest, path, ref string) (string, error)
	// MergeRequestCommits returns the newest commits, newest first, and how
	// many there are; a limit of zero returns all of them.
	MergeRequestCommits(ctx context.Context, mr MergeRequest, limit int) ([]Commit, int, error)
	MergeRequestApprovals(ctx context.Context, mr MergeRequest) (*Approvals, error)
	// MergeRequestPipeline is the latest pipeline of the merge request's
	// head, nil when there is none.
	MergeRequestPipeline(ctx context.Context, mr MergeRequest) (*Pipeline, error)
	// PipelineJobs is that pipeline and its jobs - GitHub's check runs.
	PipelineJobs(ctx context.Context, mr MergeRequest) (*Pipeline, []Job, error)
	// BranchPipelineJobs is the newest pipeline of a branch of p and its
	// jobs - GitHub's check runs on the branch's head; nil when there is
	// none.
	BranchPipelineJobs(ctx context.Context, p Project, branch string) (*Pipeline, []Job, error)
	// JobLog is a job's output as plain text. Only the repository's ID and
	// path are needed of p.
	JobLog(ctx context.Context, p Project, job Job) (string, error)
	// RetryJob runs a job again.
	RetryJob(ctx context.Context, p Project, job Job) error
	// PlayJob starts a job that waits to be started by hand - a manual
	// one, or a delayed one before its time. GitHub has none.
	PlayJob(ctx context.Context, p Project, job Job) error
	// DownstreamJobs is the pipeline a trigger job started and its jobs.
	DownstreamJobs(ctx context.Context, job Job) (*Pipeline, []Job, error)
	// Pipelines lists the pipelines a query names, newest first.
	Pipelines(ctx context.Context, p Project, q PipelineQuery) ([]Pipeline, error)
	// Jobs is the jobs of one pipeline, earlier attempts included (Retried).
	Jobs(ctx context.Context, p Project, pipe Pipeline) ([]Job, error)
	// CommitFiles is what a commit changed, file by file.
	CommitFiles(ctx context.Context, p Project, sha string) ([]FileChange, error)
	// Threads counts the threads to resolve, those not resolved yet and those
	// resolved; known is false
	// where the forge cannot say.
	Threads(ctx context.Context, mr MergeRequest) (unresolved, resolved int, known bool, err error)

	// Approve records an approval of the merge request as the token's owner.
	Approve(ctx context.Context, mr MergeRequest) error
	// Comment posts a comment on the merge request.
	Comment(ctx context.Context, mr MergeRequest, body string) error
	// CommentNote is Comment for the caller that needs to know what it created:
	// the note comes back with its ID and URL. It has no Thread, because a
	// comment on the conversation cannot be replied to as a thread.
	CommentNote(ctx context.Context, mr MergeRequest, body string) (*Note, error)
	// CreateDiscussion starts a thread on line of path, on the new side of the
	// merge request, and returns the comment it created (ID, URL and Thread).
	//
	// When the forge refuses the position - the line is not part of the diff -
	// the comment is posted on the conversation instead, its body opening with
	// a "path:line" reference. That is signalled by the returned note's Path
	// and Line being empty; a note that was positioned carries both.
	CreateDiscussion(ctx context.Context, mr MergeRequest, path string, line int, body string) (*Note, error)
	// ReplyToDiscussion adds a comment to an existing thread. thread is a
	// Note.Thread as MergeRequestNotes or CreateDiscussion report it: GitLab's
	// discussion id, or the id of the review comment that started a GitHub
	// thread. The returned note carries thread unchanged. A GitHub comment on
	// the conversation cannot be replied to, and the call fails.
	ReplyToDiscussion(ctx context.Context, mr MergeRequest, thread string, body string) (*Note, error)
	// EditNote puts new text in a comment of one's own, and DeleteNote
	// takes it away; n is the note as MergeRequestNotes reports it.
	EditNote(ctx context.Context, mr MergeRequest, n Note, body string) error
	DeleteNote(ctx context.Context, mr MergeRequest, n Note) error

	// CreateMergeRequest opens a merge request (a pull request on GitHub) from
	// one branch of p into another. It returns the request as the list would
	// hold it, without Instance, which is unagit's own. When one is already
	// open for the source branch the error wraps ErrMergeRequestExists and says
	// which, when the forge did. RemoveSourceBranch and Squash are GitLab
	// options and GitHub ignores them.
	CreateMergeRequest(ctx context.Context, p Project, req NewMergeRequest) (*MergeRequest, error)
	// CreateProject makes a repository in a group - an organisation or the
	// account itself on GitHub - and returns it as the list would hold it,
	// without Instance. What the forge cannot do on creation (a GitLab
	// license or .gitignore, a GitHub default branch) it does right after.
	CreateProject(ctx context.Context, g Group, req NewProject) (*Project, error)
	// SetDefaultBranch selects an existing branch after publishing local history.
	SetDefaultBranch(ctx context.Context, p Project, branch string) error
	// DeleteBranch deletes a branch on the server. The forge refuses the
	// default branch and a protected one.
	DeleteBranch(ctx context.Context, p Project, branch string) error
	// Merge merges the merge request, or with WhenPipelineSucceeds sets it to
	// merge itself once the head's pipeline passes. With SHA set the forge
	// refuses when the head has moved since, and the error wraps ErrHeadMoved.
	Merge(ctx context.Context, mr MergeRequest, opts MergeOptions) error
	// SetDraft marks the merge request as a draft, or as ready for review.
	SetDraft(ctx context.Context, mr MergeRequest, draft bool) error
	// CloseMergeRequest closes it without merging; its branch stays.
	CloseMergeRequest(ctx context.Context, mr MergeRequest) error
	// ReviewerCandidates lists who can be asked to review: the repository's
	// members on GitLab, those who can be assigned on GitHub.
	ReviewerCandidates(ctx context.Context, mr MergeRequest) ([]User, error)
	// SetReviewers makes these user names the reviewers asked, adding and
	// removing as needed.
	SetReviewers(ctx context.Context, mr MergeRequest, usernames []string) error
	// PausedUntil is when the server may be asked again by what polls in
	// the background, by its rate limit; zero when it may be now.
	PausedUntil() time.Time
	// BranchExists reports whether a branch is still on the server.
	BranchExists(ctx context.Context, p Project, branch string) (bool, error)
	// BranchProtected reports whether the server protects a branch - a
	// force push to it would most likely be refused; false for one it
	// does not have.
	BranchProtected(ctx context.Context, p Project, branch string) (bool, error)
	// Fingerprints says, for each watch at once, a string that changes
	// whenever what a watch follows does - a merge request's state, head,
	// comments, approvals and pipeline, a branch's newest pipeline - so the
	// watches can be read in full only when something moved. One request
	// for all of them where the forge can (GraphQL). "" for one it cannot
	// tell; an error leaves every watch to be read in full.
	Fingerprints(ctx context.Context, refs []WatchRef) ([]string, error)
	// AssigneeCandidates lists who a merge request can be assigned to: the
	// project's members on GitLab, whoever GitHub lets be assigned there,
	// the author included.
	AssigneeCandidates(ctx context.Context, mr MergeRequest) ([]User, error)
	// SetAssignees makes these user names the assignees, adding and
	// removing as needed; none clears them.
	SetAssignees(ctx context.Context, mr MergeRequest, usernames []string) error
	// LabelChoices lists the labels that can be put on a merge request: its
	// repository's, and on GitLab those of the groups above it.
	LabelChoices(ctx context.Context, mr MergeRequest) ([]Label, error)
	// SetLabels makes these the merge request's labels, adding and removing
	// as needed.
	SetLabels(ctx context.Context, mr MergeRequest, names []string) error
	// UpdateMergeRequestDescription replaces the description of a merge
	// request - to point merge requests made together at one another, once
	// each one's address is known.
	UpdateMergeRequestDescription(ctx context.Context, mr MergeRequest, description string) error

	// ResolveDiscussion marks a thread resolved, or reopens it. It returns
	// ErrNotSupported where the forge's API cannot do that.
	ResolveDiscussion(ctx context.Context, mr MergeRequest, thread string, resolved bool) error

	// HeadRef is where the merge request head can be fetched from: GitLab
	// publishes refs/merge-requests/<iid>/head, GitHub refs/pull/<iid>/head.
	HeadRef(iid int) string
	// GitUser is the user name the HTTPS credential helper hands to git; the
	// token is the password.
	GitUser() string
}

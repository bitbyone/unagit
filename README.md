# unagit

<img src="docs/unagit.png" alt="UNAGIT" width="520">

### **U**niversal **Nav**igator **A**round **GIT**

**Documentation and tutorials: [bitbyone.github.io/unagit](https://bitbyone.github.io/unagit/)**

*(Or, if you happen to watch Friends - any resemblance is purely coincidental.)*

**One place to see every repository you work with, decide where each one lands
on disk, and get into it.** Clone it, switch its branch, open it in your
editor - and when it is a merge request you are after, land in a checkout where
the whole change is already sitting there as pending edits.

GitLab and GitHub at the same time, in one list. Pull requests are merge
requests here too - one word for one thing.

```
 Repositories [1] │ Merge requests [2] │ Worktrees [3] │ Activity [4] │ Sandboxes [5] │ Board [6]   Settings [S]
 /
╭ Merge requests ─────────────────────────────╮╭ acme/api-gateway !42 ─────────╮
│   REPO              MR  TITLE           COM ││ !42  Fix login rate limiting  │
│ ● acme/api-gateway  !42 Fix login rat…    7 ││ acme/api-gateway              │
│ ○ acme/billing      !17 Invoice roundi…     ││ feat/rate → main              │
│                                             ││                               │
│                                             ││ MERGE REQUEST                 │
│                                             ││ Author       jane (Jane Doe)  │
│                                             ││ Created      3d ago           │
│                                             ││ Reviewers    john             │
│                                             ││ Approvals    1 of 2 · john    │
│                                             ││ Pipeline     ● running        │
╰─────────────────────────────────────────────╯╰───────────────────────────────╯
 DETAIL  84/84 merge requests · indexed 4m ago · scope all projects
 ? help · q quit
```

## Why

Work spread over a few dozen repositories and two forges turns into a mess of
its own: half of them cloned, half not, nobody remembers where, and the ones
you cloned last year sit in whatever directory you happened to be in at the
time. Add a review and it is a browser tab for the diff, a terminal for the
code, and a ritual of `fetch`, `checkout`, `stash` every time you switch.

unagit is the navigator over that: one list of everything, a layout on disk
that you decide instead of inherit, and one keystroke to be inside any of it.

## Install

With Homebrew, from the tap in this repository; it builds the release on your
machine from its tagged commit:

```sh
brew tap bitbyone/unagit https://github.com/bitbyone/unagit
brew install unagit
unagit           # asks for a passphrase, then walks you into Settings
```

On Windows, with Scoop, from the bucket in this repository; it installs the
release's archive, checked against its SHA-256:

```powershell
scoop bucket add unagit https://github.com/bitbyone/unagit
scoop install unagit
```

Test builds go to a nightly channel of their own, from the same tap and
bucket; it replaces the stable unagit rather than standing beside it:

```sh
brew install unagit-nightly       # or: scoop install unagit-nightly
```

Or from a checkout:

```sh
make install     # -> ~/.local/bin/unagit
```

unagit runs on macOS, Linux and Windows. On Windows the integrations with
nothing to stand on there stay off: Zellij, herdr and Ghostty, the keychain,
Neovim put aside with `Ctrl-Z`, and handing the sandbox tokens to unibox.
The configuration is under `%USERPROFILE%\.config\unagit`, as `~/.config/unagit`
elsewhere, and `unagit cd` starts PowerShell (or `$SHELL`) with unagit
waiting behind it.

`unagit --version` (or `unagit version`) prints the release it was built from.

Nothing to edit by hand. In **Settings [S]** you add servers (`a`), paste a
token, pick the groups you work with (`space`) and say where they should be
cloned (`d`). Your own account is among them - on GitLab your personal
namespace, where your own projects live, as **you (your account)**. GitLab wants a token with the `api` scope; GitHub wants `repo`
**and `read:org`** - without the latter GitHub answers the organisation listing
with an empty array rather than an error, so your orgs simply would not show up.
`v` checks a token against the server before you trust it.

Requirements: Go 1.26+, `git` 2.38+, and an editor (`nvim` by default). On
macOS the passphrase can be kept in the keychain only in a build made with a
C compiler (the Xcode Command Line Tools, which `git` there needs anyway).

## Navigating

`1` lists every repository across every server and group you picked. `○ ● ◐ ◉`
say what is on disk, and the path column says where - which matters once
different groups live in different places.

`N` puts **Changes** in its place, `1` the list back (`]` and `[` too): what changed lately in
every clone and worktree on disk - each one's newest commits, and what it
has not committed yet - newest first, so what agents did while you looked
elsewhere is in one place. It is read from a cache and kept current behind
the interface: every copy is looked at every few seconds with two quiet
gits, and only one that moved is read again; nothing spins. As on
Activity, what came since you last looked is set apart under **since your
last visit**, and counted after **Changes** in the panel's title
(`Changes [N] ●3`) while the list is shown. `Enter` shows a commit's message and files, or the files not
committed; `s` the diff - a commit's in the diff viewer, read-only, work
not committed in the Changes dialog; `o` opens the copy, `L` its log, `y`
copies a commit's id. A commit no remote has wears `↑`.

**Nothing has to be remembered.** `.` (or `Alt-Enter`) lists everything that can be done with the
row under the cursor - or with the selected rows, or the lit block of a
worktree's view, or the section of Settings - and `:` everything the screen
itself can do. Each action has its key beside it, so the list teaches the keys
as it is used; what one usually comes for is at the top and what destroys
something at the bottom. Actions are named in a word or two, and a pane at
the bottom says in a sentence what the one under the cursor does. It opens
typing into its filter, so an action is found by its name or, failing that,
by what it does; `Enter` does it, the arrows move, and `Esc` goes to the list
(`j`/`k`) - or, with nothing typed, closes it. Some actions are rare enough to have no key at
all and live only there.

**The keys keep out of the way.** Navigation comes first and no action takes
its keys; then the letter is the action's own (`d` delete, `t` tags, `L` log),
small for what stays local or can be undone and capital for the bigger form of
the same verb (`p` pull, `P` push; `r` refresh one, `R` all). Ctrl is only for
leaving unagit (`Ctrl-R` review) and for the few keys no terminal or
multiplexer keeps (`Ctrl-W`, `Ctrl-E`); nothing needs Alt, which a Mac's
terminal does not send. What is rare has no key and lives in the pickers.

**The mouse does what the keys do.** A click puts the cursor on a row, on a
section of Settings or into a field, and a click on the bar goes to that tab;
a double click is `Enter`, and the right button opens the actions of what it
is on, as `.` does - on a tab of the bar, that screen's actions, as `:`
does. Ctrl-click (or Alt-click) marks a row as space does,
Shift-click marks from the cursor to it, and a drag over a list's rows marks
them all. A click beside a dialog closes it, as `Esc` does, and reaches
nothing beneath it; `×` in the corner of the detail column closes that. While unagit
has the mouse, the terminal selects text with Shift-drag (Option-drag in
iTerm); Settings › General › Mouse gives it back.

**The terminal's tab says where unagit is.** Ghostty, iTerm2, kitty and
WezTerm name a tab by its window's title, and unagit gives it the screen in
front - `Unagit · Repositories`, `Unagit · Merge requests` - the worktree
open in its view (`Unagit · acme/gateway · feat/rate`), or in standalone the
repository and its branch. The shell's own title comes back when unagit
quits. Settings › General › Tab title keeps it at `Unagit`.

**The keys are yours to change.** A terminal or a multiplexer can still keep a
key for itself: tmux its prefix, a terminal its own shortcuts. `keybinds.toml` beside `config.yaml`
gives any action another key, several, or none:

```toml
[global]
actions = ["ctrl+space", "alt+enter"]   # the selection's action picker

[repositories]
open = "ctrl+e"
toggle_grouping = []
```

An action is known by its name in snake case (Open With… is `open_with`), in
the section for where it is done: `repositories`, `merge_requests`,
`worktrees`, `worktree_view`, `changes`, `log`, `branches`, `activity`,
`sandboxes`. `[global]` reaches it everywhere, and a section's own line wins
over it. A key given to an action is taken from whatever had it there.
`unagit keys` prints every action with its key, in the shape the file takes;
`unagit keys --check` says what is wrong in the file, as unagit does when it
starts, and a wrong line keeps unagit's own key while the rest of the file
holds. Settings › Keys › `w` writes the file with every action in it,
commented out, to start from; `u` brings a file written by an older release
up to this one's actions and keys, keeping the lines you uncommented; `r`
reads it again with no restart. `unagit keys --update` does the writing and
the updating from the command line. The
pickers, the hints and the `?` help show the keys as bound; Settings keeps
its keys.

- **Create a new repository** (`:` in Repositories) asks where - one of the
  groups picked in Settings, or a subgroup of one taken with its subgroups -
  and for its name, description, visibility, first branch, a README, a license
  and a `.gitignore`. It is created on the server, cloned at once and listed
  with the others, with the cursor on it. GitLab gets the license and the
  `.gitignore` from its templates in a commit right after; on GitHub either
  of them brings a README along, as GitHub writes them only into a repository
  it initialises.

- **New Repository from Folder…** (`:` in Repositories) starts from a directory on
  disk, with or without Git, and creates its remote repository. Type its path
  or use **Browse** when Yazi is enabled, then choose the server/group, name,
  description, visibility and first branch. Existing history is kept; the
  current branch is published, with other branches and tags when selected.
  **Changes** opens the usual file selection and commit dialog before publishing.
  Uncommitted and ignored files stay local. The remote starts empty, without
  template commits; an empty folder can remain an empty repository.

  After publishing, **Keep here** remembers the actual checkout in this
  machine's state, without changing `config.yaml`. **Move** moves the whole
  folder to the configured clone destination, keeping edits, ignored files,
  stashes and local Git history. It refuses an occupied destination, open
  sessions, linked worktrees and external Git storage. Across filesystems it
  copies all files and checks their contents, permissions and symlinks before
  removing the source. Close other editors and shells before moving.

  **Finish New Repository…** in the repository's actions returns to an
  unfinished publication or the location choice. You can also reopen **New
  Repository from Folder…** on the same directory. Progress lives under `publications/` beside
  the indexes: a failed push reuses the remote already made. If the server's
  create response was lost, unagit asks you to identify the existing repository
  before continuing. No retry force-pushes or deletes a remote repository.

- `C` clones it to disk without opening the editor. `Ctrl-C` is left to end
  unagit, as it ends any program in a terminal.
- `o` opens your editor in it at once, as it is on disk - no fetch, no
  pull. Only a repository not cloned yet is cloned first. The lists say where
  everything stands, and `p` updates it first when you want that. The same
  goes for `o` in Merge requests and Worktrees.
- `b` manages the branches. Each says whether it is in the clone, on origin
  or both and how far apart (`↑2 ↓1`), whether it is checked out and where,
  and whether it is the default or protected. `Enter` switches **that same
  clone** to it, so there is one working copy per repository, not a directory
  per branch. It is a plain checkout: nothing is fetched and no editor
  starts - `p` pulls, `o` opens - and the list closes, the row showing
  the branch now out. What is not committed goes along, as git carries it;
  when the branch has its own version of a file you edited, unagit names the
  files and offers Smart Checkout: your changes are shelved, the branch
  checked out, and they are put back onto it - or, if they collide with it,
  left on the shelf for Shelf…. `n` makes a new branch in the clone, starting from the one under
  the cursor (or another you choose); it appears in the list with the cursor
  on it, and `Enter` switches to it when you want. A branch with a merge
  request open says `!12 open`; `m` on one without opens a merge request
  from it, pushing it first if origin lacks it - and `n` on the repository
  itself does that for the branch the clone has out. `d` deletes it in the clone (origin keeps it), `D` in the clone
  and on origin, **Delete on Origin…** (in `.`) on origin only (the clone keeps it, no longer
  tracking). The default branch and protected ones are never deleted, and
  one with an open merge request is not deleted on origin. One out in the
  main clone cannot be deleted there; one out in a worktree - unagit's or
  another tool's, at the directory git lists - is deleted with that worktree
  (a grouped one's member is taken out of its group in Worktrees). What
  would be lost - commits, uncommitted edits - is counted in the question
  first. `Ctrl-W` gives the branch under the cursor a worktree, as in the
  list; one out somewhere already says where. In a worktree's view, `b` on a repository's
  block opens the same list, without `Enter`: a worktree's branch is not
  switched there.
- `Ctrl-W` gives a branch a worktree of its own instead (`n` for a new
  branch). A branch git will not check out again - out in the main clone or
  in another worktree - is listed last, dimmed, with where it is out. Nothing opens: unagit moves to Worktrees with the cursor on it, and
  `o` opens it when you want.
- `RMT` (remote) says where the clone's branch stands against origin: `✓` up to
  date, `↓3` behind, `↑2` commits of yours not pushed, `↑2↓3` both. It is read
  from the refs on disk, so it costs nothing, and read again whenever you
  switch to a list or come back to the terminal from another window - an edit
  made in your editor shows up without asking. `R` fetches every clone in the
  background first - `r` only the one under the cursor - and the header counts the fetches still running. A
  rebase or merge git stopped in the middle of shows there instead, in red.
- `CI` is the newest pipeline of the clone's branch, drawn as in Merge
  requests; a repository not cloned has none, and costs no request. It is
  read on `R` (`r` for one row) and kept for the next start; one still
  running is asked about again every 10 seconds until it ends, in every
  list. When the server does not answer - out of the VPN - the status line
  says so, never a box in front: it is asked again twice after 10 seconds,
  then after 20, 30, 50 and 80, and from the third failure it shows `?`
  (unknown); after the last it is left to a refresh.
- the edits column, headed `✎` (a pencil with a Nerd Font), counts the
  files not committed in the clone as IntelliJ sees them: `12/3` is twelve
  versioned files with changes, in blue, and three unversioned ones git does
  not track yet, in red-brown (`12` or `/3` when one of them is none).
  `Enter` lists them with the clone's branch, HEAD and the commits origin
  does not have yet.
- `c` commits the clone's versioned files as they are on disk, staged or
  not - git's index is never something to think about - while unversioned
  files stay out. The dialog asks only for the message: **Commit**,
  **Commit and Push** (`p`: the new commit goes with every earlier one not
  pushed yet) or **Commit and Force Push** (`f`: origin's copy is replaced,
  but only what was last fetched of it). `P` pushes the commits the clone
  has and origin lacks, without committing. Every push asks first - its
  question lists the commits that go - and
  offers **Force Push** beside **Push**; a branch origin has moved past is
  offered Force Push alone - or pull first, to keep both.
- `s` opens **Changes**, IntelliJ's commit window: on the left the
  files not committed in two groups - *Changes*, the versioned ones, and
  *Unversioned Files* - each name in the colour of what happened to it
  (changed blue, added green, deleted grey, unversioned red-brown); on the
  right the diff of the file under the cursor, only the places that
  changed with the old and new line numbers, added lines on green, deleted
  on red, the code coloured by its language - all of it the theme's roles
  (`diff.added_fill`, `diff.deleted_fill`, `syntax.keyword` …), which a
  theme of your own sets under `colours`. Two things are kept apart, as
  IntelliJ keeps its checkboxes apart from its selection. A file's box
  (`■`/`□`) says whether it goes into the commit: `x` ticks or unticks it -
  a whole group on its heading - and `a` all or none; the versioned files
  start ticked, the unversioned not, and only `c` reads the boxes, opening
  the commit dialog with the ticked files, an unversioned one added on the
  way. `space` marks rows on the marks' band, as in every list, and every
  other action takes the marked rows, or the row under the cursor when none
  is marked: `R` rolls changes back to the last commit, `A` adds
  unversioned files to git - they join the changes as added, ticked - `d` deletes
  unversioned files - each after asking, and saying what of the marked it
  leaves - and `x` ticks them. `d` therefore never deletes what is merely
  ticked. `Esc` takes the marks away before it closes the dialog;
  `.` lists what can be done with the marked rows or the one under
  the cursor, `:` what the dialog can do. A rolled back added file stays on
  disk, unversioned; an unversioned file is never rolled back, only
  deleted. `o` opens the whole working tree in your editor with the
  file under the cursor in front (**Open With…** in `.` asks which editor). Each file says
  how many of its lines were added and deleted (`+12 −3`, quieter than
  its name). `/` narrows the list to the paths that match, `Esc` widens it
  again. `y` copies the marked files' paths - from the repository's root
  or in full - their folders, or their changes as a **patch** another
  checkout applies (`git apply`, IntelliJ's Apply Patch); `D` shows them
  in Hunk; `I` writes unversioned files into `.gitignore`, each by its own
  path. Coming back to unagit's window reads the changes again. `Tab` goes into the diff to scroll it, and so do `l` and `Enter`
  where the tree has no use for them; `h` folds a group or goes up from a
  file to its group, and from the diff - scrolled back to its left edge -
  back to the list. The same dialog opens on
  a worktree, a repository of a group's view, and a merge request's branch
  worktree - never on a review, whose changes are the merge request's.
- `p` updates the clone: a fast-forward when nothing of yours is in the way, a
  rebase of your commits and uncommitted edits onto origin when there is. If
  that would conflict - your edits touch a file origin changed, or your commits
  clash with origin's - it refuses and leaves the clone exactly as it was, for
  you to sort out by hand. `U` does the same for every clone at once,
  passing over those without an upstream and naming the ones it left alone.
- `m` jumps to that repository's merge requests, `w` opens it in the browser,
  `d` deletes it from disk - after warning about uncommitted or unpushed work.
- `/` fuzzy-finds, **only what is cloned** in `v` hides everything you have not cloned, `x` hides a
  repository you never want to see.
- **only with commits to push** and **only behind origin**, in `v`, keep the
  clones whose branch has commits origin lacks, or lacks commits origin has -
  either, with both on; **Toggle Out of Sync Only** in `:` turns both on or
  off at once. They go by what was last read: `r` fetches first.
- `v` also lists the columns in the order they stand, each with an eye: space
  hides one or shows it again, in Merge requests and Worktrees too. What you
  hide is kept in `config.yaml` under `filters.hidden_columns`; the column a
  row is - the repository, a merge request's title - always stays. A merge
  request's `ASSIGNEE` and `REVIEWER` start hidden and are shown there
  (kept under `filters.shown_columns`): as many names as fit stand whole,
  and the rest are counted, `+2`.
- The `NEW` column counts the commits pushed to a merge request since your
  review last checked out its head (`●` when they are not on disk to count),
  `APPR` its approvals - `✓` when you approved, `1/2` of those asked for -
  and `CI` its pipeline: a full circle green when it passed, red when it
  failed, a turning one while it runs, an empty one in blue while it waits
  its turn and grey when it was skipped. `COM` counts
  the threads still to resolve, in amber, where GitLab says; on GitHub it
  counts who has said something. All of it is read on `R`, and the
  refresh sums up what it found: new merge requests, ones with commits
  since your review, failed pipelines, worktrees tidied away. A column
  nothing has anything in stays out of the way.
- `R` runs behind the list, not in a dialog: the header turns a spinner,
  and the lists stay there to move in and read.
  The pipeline, approvals and threads are asked only of the merge requests
  the list shows - a hidden author's, a hidden repository's, the drafts you
  hide keep what was last known - so hiding what you never look at makes
  the refresh faster. The header's end, before `? help`, says how far it
  has got, as it does for `r` on one row, for fetches and for whatever
  else runs behind the lists, and what was just done is said there too;
  a warning or an error comes up in a box of its own until `Esc`. When the
  terminal is too narrow for both, that end takes a line of its own just
  above the status line.
- Space marks rows in Repositories and Merge requests, and the keys then
  act on every marked row at once: `x` and `H` hide, `r` refreshes, `p`
  pulls, `C` clones, `t` tags, `*` stars, `y` copies one of each
  a line, `V` marks merge requests reviewed, `Ctrl-W` makes one grouped
  worktree of repositories. `.` lists what the marks can do. `:` in
  Repositories also pulls every favourite at once.
- Repositories' `SIZE` is what a clone takes on disk with all its
  worktrees - its merge requests', reviews', branches', grouped ones' -
  measured behind the list at the start and again as the last step of `R`,
  or on its own by `:` › Measure Sizes Again. With `SIZE` hidden and the
  list not ordered by size, nothing is measured until it is shown again.
- With a GitHub account, `:` in Repositories › View Starred Repositories…
  lists what you starred, with its language and stars: `Enter` reads the
  README, drawn from its markdown (`O` opens it in your editor), `w` the
  page in the browser, `C` clones it. A repository cloned from there joins
  Repositories, though none of your groups holds it, with a star badge
  saying where it came from (`index-starred.json` keeps it there).
- `+`, from anywhere, is Find Repository…: it opens typing, over every
  repository unagit knows, the hidden ones too, each row saying whether it
  is listed, hidden or new. Once typing pauses (three letters or more) the
  servers are asked as well - GitLab for the projects you are a member of,
  GitHub for the repositories of your account and your organisations - with
  a spinner in the dialog's edge while they answer. What they find is
  matched with the rest, so a good match from a server goes above a poorer
  one, and the cursor stays on the best. Nothing is listed ahead of time.
  `Enter` brings the repository in: a hidden one is shown again, one no
  group of yours has is listed on its own (`repositories:` under its server
  in `config.yaml`) - never its whole group with the rest hidden, which
  would let in every repository made there later - and the cursor goes to
  it, its merge requests read behind. Settings › Groups lists those under
  their server: `a` adds one, space takes one back.
- Authors and reviewers are shown by name. GitLab's lists carry the names;
  GitHub's carry only logins, so `R` asks for the names it does not know
  and keeps them in `index-users.json` for a month.
- `V` marks a merge request as reviewed without opening it - read in the
  browser, or in Hunk with `D` - so `NEW` and the commit log count only what
  is pushed after.
- `J` shows the head's pipeline: its jobs, the first that failed under the
  cursor. The same `J` works on a repository (the clone's branch, or the
  default branch before it is cloned), on a worktree (its merge request's
  pipeline while one is open, else the branch's), and on a grouped worktree,
  where it asks which repository first. The jobs still to run are there
  too: a manual one (`▶`), which `R` starts, a delayed one (`◷`), which `R`
  starts at once, and a trigger job (`↳`), on which `Enter` lists the
  pipeline it started and `Esc` comes back. What another tool reports to
  the pipeline - Atlantis's plan and apply, GitLab's external stage, a
  status on GitHub - is listed last, in its stage `external`: it counts in
  the pipeline's state, so a pipeline running for it alone shows what
  runs. It has no log here and cannot be run from here: `Enter` opens its
  page. `Enter` reads a job's log - its end,
  in the colours the job printed it in, `Ctrl-D`/`Ctrl-U` by half a page,
  `Ctrl-F`/`Ctrl-B` by a whole one - `R` runs it again, `w` opens it, `W`
  the pipeline, and the jobs stay open behind the browser. A job run again
  keeps its earlier attempts under it (`↺`), whose logs can still be read,
  and `P` lists the earlier pipelines of the same merge request or branch;
  `J` in a commit log lists the pipelines of the commit under the cursor.
  A commit's detail lists the files it changed with the lines gained and
  lost, from git or, when the commit is not on disk, from the forge. While a pipeline
  runs, its jobs are read again every few seconds and change in place
  (the title says "following"), and a running job's log keeps growing at
  its end, as `tail -f` does, unless you have scrolled up; neither forge
  pushes changes, so this is asking again, and it stops when nothing
  moves any more. On GitHub the jobs are the check runs, and the log is
  GitHub Actions', which GitHub gives only once the job has finished.
- `v` in Merge requests narrows them to yours, to those you review or are
  assigned to, or both, and can leave the drafts out.
- When `R` finds a merge request merged or closed, its worktrees are removed
  without asking - unless they hold work of yours: uncommitted changes,
  unpushed commits, your own edits in a review, comments not yet published.
  Those are kept, and named; `d` on the repository in Repositories deletes
  them. A kept review is also a row of Worktrees, marked with an eye and its
  merge request's number, its edits your own: Enter or `o` opens it,
  `d` deletes it.
- `H` on a merge request hides its author's merge requests - Renovate's, a
  CI bot's - and the header counts the hidden authors. `x` there does the
  same for the repository's merge requests, the repository itself still
  listed in Repositories (`H` there does it too); hiding the repository
  everywhere is Repositories' own `x`. `v` in Merge requests
  turns the filter off for a while, or, space on an author, shows that one
  again for good.

**Where things land is yours to decide.** A repository is cloned under the
first of: its exact repository destination (`e` in Repositories), its group's
own directory, its server's, the global default. So
`acme/platform` can live in `~/work/platform` while everything else stays under
`~/unagit`, and a subgroup can override its parent. It is one keystroke (`d`)
in Settings, and it applies to everything cloned afterwards.

```
<root>/<group>/<repo>                        the clone you switch branches in
<root>/<group>/.unagit/<repo>/<iid>-<branch>     a branch worktree for one MR
<root>/<group>/.unagit/<repo>/review-<iid>-<branch> a review worktree for one MR
```

The repository PATH column shows planned destinations in a dim colour until cloned.
Repository directory overrides bypass all root and group rules. Worktrees live in
`.unagit/<directory-name>` beside that exact destination. Existing `.mrs` and
`.reviews` worktrees remain available in their original locations.

## Grouped worktrees

Work that spans several repositories - a change to an API and its two clients,
say, or a task for an AI agent that has to see all of them - wants them in one
folder. In Repositories, `space` selects a repository and moves on (the header
says `SELECT 3`, and the selected rows have a band of their own; `Esc` clears
it); `Ctrl-W` on a selection then asks for:

- **New branch** - required: the group always works on a branch of its own,
  made in every repository.
- **Folder** - the name of the folder; it follows the branch until you change it.
- **A base branch for each repository** - where its new branch starts, and
  what `p` rebases it onto until it is pushed. It starts on the branch the
  main clone has checked out, or the default branch for a repository not
  cloned yet (it is cloned on the way). Any branch is offered except one a
  worktree has out - a worktree is not built on another worktree's branch.

```
<root>/.unagit/groups/<folder>/<repo>     a worktree of each repository
<root>/.unagit/groups/<folder>/.unagit-group.json
```

**A repository at a time.** **New Worktree…**, from any screen in the `:`
picker, puts a group together with each repository on a branch of its own.
It asks for the folder's name, then opens a search of your repositories,
typed into at once (`Esc` goes to its list, for `j` and `k`); the one picked opens a search of its branches the same
way - a name no branch has is offered as a new branch, made from the default
one - and goes into a list of what is taken. In that list `a` adds the next
repository, `Enter` picks another branch for the one under the cursor, `x`
leaves it out, `r` renames the folder and `c` makes it, the cursor on its
new row in Worktrees. A repository not cloned yet is cloned on its default
branch first, so that branch - like one the clone or a worktree has out -
cannot be picked: git checks a branch out once. A new branch is made after
the clone. Nothing is made
before `c`, and a refusal then goes back to the list to put right. The group
has no branch of its own, so a repository `a` adds to it later is asked for
its branch too.

In Worktrees the group is one row marked `◆`, `REPOS` says how many it holds,
and `Enter` opens it as a view of its own (see below).
`o` opens the folder, `p` updates every repository in it (see below), `P`
pushes every repository that has commits origin lacks - a branch with nothing
of its own yet stays local, rather than leaving an empty branch on origin -
and `d` deletes the worktrees - the branches and the main clones stay. A
branch pushed too early is taken off origin again from a repository's
branches (`b` on its block in the view, **Delete on Origin…** on the branch).

A group grows and shrinks a repository at a time. `a` lists the repositories
not in it yet, filtered as you type; the one picked gets the group's branch,
made from the branch you choose, or checked out when it has it already - a
group without a branch of its own asks which branch to check out. `x` takes
one out: its worktree goes, its branch stays in the repository, and the last
one stays, since `d` deletes the group.

`n` opens a merge request in every repository of the group at once, from the
branch they share. One form takes the title and the description - proposed
from the commits of all of them - and, for each repository, the branch to
merge into: the one its worktree was made from, unless you pick another, or
`(no merge request)` to leave that repository out of this round.
unagit pushes what origin lacks, opens them one by one, and once every address
is known ends each description with a **Related merge requests** list linking
the others. A repository that would need a force push, or has nothing to
merge into its target, is named and left out; the rest go ahead.

A merge request closed or merged on the forge is let go on `R` in Worktrees:
the worktree stays as it is, it just has no merge request any more, and `n`
can open a new one.

Run it again when another repository has caught up: the merge requests
already open stay as they are - their new commits are pushed - only the
missing ones are opened, and every description's list is written afresh,
the earlier merge requests' too. The text above the list is left alone.

**Incomm in a grouped worktree.** An editor or an agent opened on the group's
folder keeps one Incomm store there, for all its repositories: a comment on
`gateway/src/x.go` is a comment on `src/x.go` in the gateway repository.
unagit gives the folder that store when it makes the group, so Incomm does not
settle in some folder above it, and reads it repository by repository: `P` on
a merge request in Merge requests publishes the comments on its repository's
folder, with their paths as the repository names them, and the list counts
them as waiting. In Worktrees, `R` also brings the comments of the merge
requests open from every worktree - `r` those of the one under the cursor - a group's into its one store - and `COM`
counts what Incomm holds, amber while some of it waits to be published.
Opening never waits for comments: on your own work they come second.

`c` commits a worktree's versioned files as they are on disk - staged or
not, deletions too - and leaves unversioned files out, as in Repositories;
in a grouped worktree it commits every repository at once. One message
serves all of them; any repository can be given its own instead, and the
commit can be pushed with it.

### How old, how big

Worktrees also says how old each one is and what it takes: `CREATED` is when
it was made, `SIZE` what its files take on disk - a group's summed - with
whatever was built in it, but not the object store it shares with its clone.
Sizes are measured in the background the first time a worktree is seen, and
again on `R`. Nothing is removed for being old or big; that stays your call,
with `d`.

### Keeping worktrees current

A branch unagit makes - in a grouped worktree, or with `n` in the `Ctrl-W`
picker - remembers the branch it was made from (`git config
branch.<name>.unagitBase`). Until it is pushed, Worktrees measures it against
origin's copy of that base: `RMT` says `↓2 behind main`, and `p` rebases it
onto it. Once pushed it has an upstream of its own and follows that instead,
as a clone does in Repositories - a pushed branch is never rebased onto its
base, since that would rewrite what origin has and need a force push, which
unagit does not do. The same rules apply: a fast-forward when nothing local is
in the way, a rebase otherwise, and nothing at all when that would conflict.
`R` fetches first, `U` updates every worktree. Whether a rebase would
stop on a conflict is forecast before anything is tried - git merges the two
in memory - so `RMT` says `↓2 behind main · conflicts` (or `diverged ·
conflicts`) ahead of time, the detail names the files, and `p` or `Ctrl-R`
refuse saying where.

`Ctrl-R` goes further: it puts the branch - its commits and its uncommitted
edits - on top of its base as it is now, pushed or not, so that it reads as
made from today's base. It is done only when it goes through without a
conflict; otherwise nothing changes. A pushed branch then differs from origin's
copy and its row says **force push required**: `P` asks, then pushes with
`--force-with-lease` set to exactly what origin had before the rebase, so a
commit someone pushed in the meantime makes git refuse instead of being lost.
Every other force push is chosen in a question - **Force Push** beside
**Push** in `P`'s, or the commit dialog's **Commit and Force Push** - and
its lease is origin's copy as last fetched.

A branch made outside unagit has no base of its own. Origin's default
branch stands in for it: `B` diffs against it and `Ctrl-R` rebases onto
it when asked, but `p` does not rebase a branch not pushed yet onto a base
nobody set, nor is the branch measured against it. **Set Base…** (in the actions, `.`; in Repositories
too, for a clone on a branch other than the default) picks one from the
repository's branches - the base there is first, then the default branch,
then the target of the merge request open from the branch - and records it as
unagit would have. Choosing again replaces it. **Rebase onto…** rebases the
branch onto any branch picked from the same list, once, under the same rules
as `Ctrl-R` - nothing that would conflict, a force push with a lease after -
and leaves the base as it was.

The edits column (`✎`) counts the files not committed - versioned, then
after a slash unversioned, as in Repositories - so work in progress shows
before it is committed; a grouped worktree adds up its repositories.

`CI` is the newest pipeline of the worktree's branch itself, read on `R` and
`r` as in Repositories, and `J` lists its jobs. A merge request open from the
branch has its own pipeline in the merge request list, and `m` goes there,
with the cursor on it. A grouped worktree has a branch in each repository and
leaves `CI` empty; `J` and `m` ask which one.

`Enter` opens a worktree as a view of its own, in blocks: a block for every
repository - one for a worktree of its own - and, for a grouped one, a block
for the whole group above them. `j`/`k` light a block, and the keys act on the
one lit: on the group, `p` updates every repository, `C` commits everything,
`n` opens the merge requests of all of them, `a` adds a repository; on a
repository, the same keys do it for that one alone, and `w` opens its merge
request in the browser, `c` its conversation, `l` the commits of its branch
(Enter shows one in Hunk), `x` takes it out of the group. Each block is framed,
the lit one in the bright border, and lists under a label each what the branch
was made from and how far that has moved, where it stands against origin,
what is not committed, its merge request and its comments. Git is asked about
every repository at once and the view is drawn when all of them have
answered; until then it says it is reading.

## Integrations

Configure integrations in **Settings → Integrations**. Each integration has
its own card - Zellij included - with its state at the right of its title:
**enabled**, **disabled** or **not installed**. Press `e` to enable or
disable it and `c` to check installation. The cards stand under the kind of
integration they are - Editors, Review, Terminals, AI Agents, Files &
Navigation - three across on a large screen, two on an ordinary one, one on
a narrow one; `h` `j` `k` `l` and the arrows move between them as they are
drawn, `Tab` through all of them in order, and `h` from the first column
goes back to the sections.

### [Incomm](https://github.com/bitbyone/incomm)

Incomm displays merge request comments in your editor. Install `incomm` -
`brew tap bitbyone/incomm https://github.com/bitbyone/incomm && brew install
incomm`, or on Windows `scoop bucket add incomm
https://github.com/bitbyone/incomm; scoop install incomm` - then enable its
integration. When you open a review with `Ctrl-R`,
unagit imports comments before starting the editor.

Imported comments keep the reviewer name and a link to the merge request.
Replies use their thread's file location, and unchanged comments are not
duplicated when you reopen the review. General comments without a file
location are skipped. Comments on deleted lines or missing files are marked
as orphaned and remain visible in Incomm's explorer.

If the import fails, unagit shows the error before opening the editor.

### [Hunk](https://github.com/modem-dev/hunk)

Hunk is a terminal diff viewer made for reviewing a whole changeset. Install
`hunk` on PATH - the integration is on as soon as it is found, and `e` in its
card turns it off. `D` hands it the terminal the way an editor gets it, always
on what the row's working tree has not committed - staged, unstaged and new
files. In a review worktree that is the whole merge request; in a grouped
worktree, every repository in one review. A merge request with nothing on
disk gets its review made first - the repository cloned if need be - so `D`
down the list never stops to ask for `C`.

`B` in Repositories and Worktrees shows everything since the branch's
base instead: its commits and what is not committed, measured from a
worktree's base or a clone's upstream. One commit at a time is the commit
log's - `L`, then `d` on the commit.

Hunk reads one repository at a time, so for a grouped worktree unagit puts the
changes of its repositories together into one patch, new files included, and
opens that.

With Hunk turned off (`e` in its card) or not installed, every one of these
opens **unagit's own diff viewer** instead: the Changes dialog read-only -
the files on the left, a grouped worktree's under each repository's folder,
the diff of the one under the cursor on the right - with nothing to commit,
roll back or delete. `D`, `B`, `d` and `D` in a commit log, a run of marked
commits, a merge request's review: all of them.

### [chezmoi](https://www.chezmoi.io)

chezmoi clones your dotfiles repository into a directory of its own and
applies it from there, so a second clone of it under the root would only
drift apart from the first. With `chezmoi` on PATH the integration is on, and
at every start unagit asks chezmoi for its working tree and origin and pairs
that with a repository of the list.

That repository wears a **↗ Managed by Chezmoi** badge, first in the tags
column. It is not a tag: you cannot put it on or take it off, it is never
written to the configuration, and hiding the tags keeps it. Opening the
repository opens chezmoi's checkout, which counts as cloned. Its branch and
review worktrees and its merge requests work as usual, under the root where
unagit would otherwise have cloned it, not beside chezmoi's directory.

chezmoi's checkout stays chezmoi's: deleting the repository deletes only its
worktrees, switching a server's clone protocol leaves its remote alone, and
`e` cannot move it. Turn the integration off with `e` in its card to clone
the repository like any other.

### [Zellij](https://zellij.dev)

Inside Zellij, the selection action picker (`.` or `Alt-Enter`) has
**Open in Zellij Tab**, **Open in Zellij Vertical Split** (beside unagit)
and **Open in Zellij Horizontal Split** (below it), and a merge request the
same with **Review**. They are found by typing - `tab`, `split` or `vs`,
`hs` - and use the default terminal editor, or ask among terminal editors
when the default opens a window. `O` (**Open…**) chooses the editor and
the place in one form. The opening keys keep using unagit's own terminal.

A repository is cloned if needed; a merge request gets its branch worktree,
as with `o`. A worktree or the lit block of its view opens its own
directory, and a group opens its folder. Tabs are named after the repository,
merge request, branch or group. Unagit stays usable while the editor runs.
The pane closes when its editor exits.

`unagit sessions` and `unagit cd` include these panes, and Neovim wears the
usual open-editor marker. Records follow the pane in its original Zellij
session, including after unagit exits; a later instance finds them again.
Neovim in a pane is the same Neovim as in unagit's own terminal: it runs
until `:qa`, and **Ctrl-Z** puts it aside - the pane closes, the editor
runs on with its buffers and unsaved changes, and `E` lists it. Opening its
directory again brings it back where you ask: `o` or Enter in `E` in
unagit's terminal, a tab or split in a pane of its own. While it still has
its pane, opening the directory goes to that pane instead of starting a
second Neovim. From a unagit outside that Zellij session the pane cannot be
brought forward, so unagit asks: **Attach Here Too** opens the same editor
in this terminal as well - both windows show the same files and cursor,
sized to the smaller - and **Take Over** puts the pane's window aside, as
Ctrl-Z there would, and opens it here. Taking over is offered only while
the pane is its one window. Closing a pane by hand, rather than with
Ctrl-Z, ends the Neovim in it. Each opening also records a
zoxide visit when that integration is enabled.

Requires Zellij 0.45.1 or newer. No setting is needed; the actions appear
only inside Zellij. tmux is not implemented yet.

### [herdr](https://herdr.dev)

herdr is a terminal multiplexer made for coding agents. Inside it, unagit
treats it as it treats Zellij: **Open in herdr Tab** and the two splits
open the editor in herdr's tabs and splits, beside unagit, and the records,
the open-editor marker, `E` and Ctrl-Z all work the same.

From anywhere - herdr or a plain terminal - an agent can be started in herdr
(**Open with Claude Code in herdr** and the other agents, below): every one goes to a
workspace called **Unagit Agents**, a tab each, named after the repository,
merge request or branch, and herdr is switched to it. Bringing herdr's
window forward is yours: unagit does not know which key or window shows it.
herdr itself starts the agent, so it follows what the agent is doing.

The integration is on whenever `herdr` is on PATH; `e` in its card turns it
off. Requires herdr 0.9 or newer.

### [Ghostty](https://ghostty.org)

On a Mac, **Open in Ghostty Window** and **Open in Ghostty Tab** open the
default terminal editor in a new Ghostty window or tab, and - when unagit
runs in Ghostty itself, not in a multiplexer inside it - the Ghostty splits
open it beside unagit; agents can be opened in the same places. Ghostty is scripted through AppleScript: macOS asks once
whether unagit may control it. Ghostty keeps a terminal whose program has
ended open until a key; unagit closes it instead. A tab cannot be opened
when tabs are turned off in Ghostty's configuration - use a window.

### [Rex](https://www.superlogical.com/rex)

**Open in Rex Session** opens the default terminal editor in a tab of Rex's
Unagit session - made the first time, and kept running by Rex's server -
from any terminal, as long as `rex` is on PATH. When unagit runs in a Rex
terminal itself, not in a multiplexer inside it, **Open in Rex Tab** opens a
new tab of the session unagit is in and the Rex splits open it beside
unagit; agents, and a sandbox task's **Resume with <agent> in …**, can be
opened in the same places. A tab is named after what it opens. unagit drives
Rex through its `rex` command (the copy beside the server, `REX_BIN_DIR`,
when it says), runs the program with unagit's PATH, and finds what it opened
again by the block's id; while Rex's server cannot be reached, nothing it
runs is taken for closed.

Rex's app keeps its own tab in each session, apart from the server's focus,
so unagit asks the app to show what it opened, and what Go to Agent or
**Resume…** of a task at work goes back to (`rex do session.select`). The app
takes that from `rex` only with **Remote Control** on (Settings › Server ›
Client Info); without it the tab opens, and unagit says what to turn on.

### Coding agents

Claude Code, Codex, Copilot CLI, opencode and Antigravity are integrations of
their own, each on whenever its command (`claude`, `codex`, `copilot`,
`opencode`, `agy`) is on PATH. Each adds **Open with <agent>…** to the
actions of a repository, a merge request and a worktree, and **Review with
<agent>…** to a merge request's: the directory is prepared as `o`
prepares it - cloned, the branch worktree made - or the review as `Ctrl-R`
makes it, the change unstaged, and then the agent starts there, where you
choose: **This Terminal** (unagit is suspended until the agent ends), a tab
or split of the Zellij or herdr unagit runs in, a tab of herdr's Unagit
Agents workspace, a Ghostty window, tab or split, or a Rex tab, split or
the Rex Unagit session. The places are listed
in the order they are usually chosen.

### [unibox](https://github.com/bitbyone/unibox)

unibox runs coding agents in Docker Sandboxes (sbx) made from a team's env
files: an **env** names a team's `*.sbxenv.yaml` files, the **sandbox** is
the VM sbx creates from it, and each sandbox holds **tasks** - your
checkouts mounted, or fresh clones from the forge - with an agent on them.
The **Sandboxes** tab, `5`, is one interface over it, laid out as Activity
is: the sandboxes as cards on top - running or stopped, their agents and
tasks, the context marked - beside them the environment (the context, the
default env, unibox's switches, the tokens sbx keeps), then the tasks of
every sandbox with their repositories, branch and agent, **active** while
one is at it, and under them the envs - each one's sandbox, what it lacks,
its agent - and the log of every command unagit gave unibox and what it
said. The detail follows the panel with the focus. Without `unibox` on
PATH, or with it turned off in Settings › Integrations, the tab is grey and
says so. **Set Up Unibox…** (`I`, or `Enter` on the grey tab) lists what a
first sandbox needs - the team's repository walked through `unibox init`,
each env's values, its tokens, its sandbox, then unibox's doctor - and
`Enter` does a step. **Unibox Init…** on a repository (`.`) lists
its sbxenv files, each new or the env it already is; `Enter` sets up the
one under the cursor and `i` every file, or the marked, and the rest -
sbx, your values, the tokens, the sandboxes - is `unibox init --file …`
asking in this terminal. A repository not cloned is cloned first, by
unagit or by unibox under its own data directory.

The tab counts, from every screen, what the sandboxes still lack
(`Sandboxes [5] !2`): an env that does not load or wants a value of yours,
a sandbox older than its env. Only unibox's doctor knows the last, so
unagit asks it when you open the doctor (`D`) and right after a pull - or a
rebase - moves the team's repository an env is read from: a sandbox made
before the move reads **env changed** among the envs, and unagit offers to
recreate it then and there. **Delete from Disk…** on a clone that a task
mounts says so in its question, first when an agent's session is open in
it.

The **context** - the sandbox unibox works in when not told - rides on the
tab bar inside **Sandboxes [5]**, quieter than its name, on every screen.
unibox is read again when the tab or the terminal comes to the front, and
on `R`.
Everything is read from unibox's `--json` and every change is a unibox
command; unagit reads none of its files. On a task `r` resumes its agent and
`a` another of the sandbox's, where you choose - this terminal, a Zellij or
herdr tab or split, herdr's agents workspace, a Ghostty window - and typing
in the picker finds each agent in each place (**Resume with Claude Code in
Zellij Vertical Split**). A task at work shows under WHERE the terminal its
agent runs in, where unagit can tell - a Rex block, found by the process
unibox runs it in whoever started it there, or the tab or split unagit
opened - and `f` (**Go to Agent**) brings it forward, as `r` does rather
than starting it twice; `s` is a shell in it, `i` its instructions, `+`
adds a repository, `Ctrl-E` renames it, `d` removes it. The tasks say
when each was made (CREATED); `Ctrl-L` locks one against removal -
`unibox task lock`: nothing removes it, forced or with its sandbox, until
`Ctrl-L` unlocks it - and a locked task wears a red lock before its name. On a sandbox `n` starts a
new task - **New Sandbox Task…** (in `:`) does from any screen, in the context's sandbox, the
repository or worktree under the cursor marked: Space marks as many
repositories as it needs among your clones, worktrees and the env's index
(its `on` and `always` ones marked to begin with), then a form names the
task and its branch, mounts the checkouts or clones them all from the forge,
pushes or not and picks the agent. It is checked first with `unibox task
check` and pushed only on **Push and Start**; `p` its ports, `f` its network, `M` its resources, `x` stop,
`C` recreate, `d` remove; among the ports `a` names one of yours and `d`
forgets it. On an env `c` creates its sandbox, `V` your values, `K` its
tokens, `p` its ports - the team's and yours, made or not - `i` its
repository index. `U` is unibox's own settings, `D` its doctor, `T` the
tokens unagit keeps for the sandboxes, and `Y` **Your Unibox
Configuration…**: everything you said to unibox, a tab for each kind -
settings, values, ports, repositories, the tokens sbx keeps, network rules
- `Tab` or a tab's number between them, `Enter` managing one, `a` adding,
`d` forgetting. A
token is stored by sbx, unibox asking for it in this terminal, or kept by
unagit: `t` among an env's tokens - which runs `claude setup-token`, or
opens the page where the token is made, then asks for it - keeps it in
unagit's vault, and `unibox secret set --command` has sbx run `unagit
credential get <service>` on the host whenever it wants the token. It asks
the running, unlocked unagit over a socket - closed or locked, there is
none, and nothing keeps the passphrase. Every handout is in Activity; a
forge token is never one.

From a repository, marked repositories, a worktree, a grouped worktree or
a merge request,
**Sandbox with Claude Code in web…** starts an agent in the context's
sandbox, asking only where; **Sandbox with Claude Code…** asks which sandbox
only when more than one runs it; **Open in Sandbox…** asks everything. A
clone is mounted; a worktree - or each repository of a grouped one - is
cloned in the sandbox at its branch, as unibox cannot mount a worktree; a
merge request is cloned on its source branch. Marked repositories go into
one task together, mounted while every one is cloned, else all cloned from
the forge. A repository's directory in the sandbox is named after it, one
unibox would not take - `aedi.nvim` - as `aedi-nvim`. unibox takes the task
it last made for the same repositories and branches; while an agent is at
work in it, unagit offers to go to it or to start a new task beside it,
`gateway-2`. **Add to Unibox Index…**
names a repository in unibox's index of repositories - on marked
repositories, all of them at once. See the
[Sandboxes guide](https://bitbyone.github.io/unagit/guide/sandboxes).

The tasks share their panel with **Repos** - `P` shows it, `t` the tasks
again: unibox's catalog of repositories, what its tasks are given by name,
each with who names it (the team or you), for which envs, and what it is;
the detail has the rest, its description first, and `o` goes to the
repository in Repositories. **Index All Repositories** (in `:`) names every
repository of your list - not the hidden ones - in the catalog for every
env (`unibox repo add -g` with its address), and has unibox's agent
describe each (`unibox repo describe --ai`): all are named first, at
once in the catalog, then described one after another, the
description kept in unibox's catalog and in unagit's alike. It happens
again only when the list gains or loses a repository: a new one is named
and described, one gone that unagit named is forgotten. A repository
you have cloned is told to unibox as its checkout (`unibox repo add -g`
with the clone's directory), so unibox's tasks mount your clone rather
than clone it again - at once, and for one cloned later as soon as it
is; FROM says `mount` then. A repository
unagit named wears `⟳` in the catalog, one still waiting for its
description `⧗`; a description that fails - a
sandbox that cannot clone it - is tried once more, then marked with a red
`!`, and the detail says why. **Regenerate Descriptions** describes them
all again; **Regenerate Description** one.

Every repository can have a **description** of unagit's, beside the
forge's own: `i` (**Edit Description…**) writes it, and `g` in that dialog
has a provider generate it - unibox's agent, which reads the repository in
a sandbox, the dialog's edge spinning meanwhile; with more than one
provider it asks which. It shows in the repository's detail, with who
wrote it. Saved, a description goes to unibox's catalog where that names
the repository; one you wrote or edited is yours, and nothing writes over
it unless you regenerate it.

### Where things open

Opening is three questions: what - the clone, a merge request's branch or
its review, a worktree - with what, and where. The action pickers answer
them in three tiers:

- at the top, **Open** (`o`) and **Review** (`Ctrl-R`) in the default
  editor here, **Open With…** (in `.`) in an editor you choose, and
  **Open…** (`O`), a form of all three questions - Branch or Review on a
  merge request, an editor or an agent that is on, and the places that one
  can go - filled in as it was last used for that kind of row;
- at the bottom, **Open with <agent>…** and **Review with <agent>…**, which
  ask where;
- found only by typing, and run at once: every place for the default
  editor - **Open in Zellij Vertical Split**, **Review in herdr Tab**,
  **Open in Ghostty Window** - and every agent in every place - **Open with
  Claude Code in Zellij Vertical Split**, **Open with Codex in herdr**.

**with** names the tool and **in** the place, and `…` ends a name exactly
when another choice follows. Short words find them too, shown under the
picker: `cc` and `claude` for Claude Code, `cx` and `codex` for Codex,
`vsplit`, `vs` or `split` for a vertical split, `hsplit` or `hs` for a
horizontal one, `tab`, and `rev` for a review - so `cc split` puts Claude
Code in a vertical split first.

**Activity [4]** lists the agents started from unagit - never the others
herdr runs - beside the watches (below): what each works on and, for those
in herdr, what it is doing - **waiting** for an answer is under *needs you*,
**working** under *under way*, **idle** and **ended** (the agent left only
its shell) under *quiet* - and its detail says where it runs. The number
waiting is on the tab from every screen. `Enter` goes to the agent: its herdr tab, its Zellij
pane, its Ghostty terminal or its Rex block; with Ghostty on and unagit outside herdr, the
Ghostty terminal herdr runs in comes forward too - a quick terminal included
- found by the title herdr gives it, `<host>: <workspace>`. `x` closes an
agent in herdr after asking, `o` opens its directory in the editor, and
**Running Agents…** (in `:`) lists the agents over any screen. In herdr the agent's icon is drawn
from the Nerd Font where the terminal has one.

### [Yazi](https://yazi-rs.github.io)

With `yazi` on PATH, **Browse Files** appears in the selection action picker
(`.` or `Alt-Enter`) on repositories, merge requests, worktrees and the
lit block of the worktree view. Settings › Integrations › Yazi `e` turns it
off. A repository is cloned if needed; a merge request opens its review
worktree first, its branch worktree otherwise, or prepares a review when
neither exists. Groups open their folder.

Yazi gets the terminal until you leave. Choosing a file opens it in the
default editor with the original repository as its working directory;
without a usable default, unagit asks which editor to use. An existing
Neovim server opens the file in a new tab, keeping unsaved buffers. Quitting
without choosing a file returns to unagit. While browsing, the directory is
listed by `unagit sessions` and `unagit cd`.

With unagit's zoxide integration on, both the starting directory and a
different final directory count as visits. Intermediate visits are Yazi's:
put `require("zoxide"):setup { update_db = true }` in Yazi's `init.lua` to
record them. The Yazi card shows a hint from that file, without running Lua
or changing your configuration.

The [unagit.yazi plugin](contrib/yazi/unagit.yazi/README.md) goes the other
way: jump from Yazi to any unagit directory, or only to open sessions.
Install with `ya pkg add bitbyone/unagit:unagit`, then add
`{ on = ["g", "u"], run = "plugin unagit" }` to `mgr.prepend_keymap` in
`keymap.toml`. `plugin unagit -- sessions` chooses from open sessions.
The plugin requires Yazi 26.9.1 or newer.

### [zoxide](https://github.com/ajeetdsouza/zoxide)

With `zoxide` on PATH the integration is on automatically; `e` in its card
turns it off. Opening an editor, returning to a running editor, or entering
a directory with `unagit go` or `unagit cd` records a visit, including with
`--print`; `unagit attach` records a return to its editor too. Making a clone or worktree alone records nothing. Removing one
forgets its directory, and deleting a group forgets its members and folder.
Zoxide's own `_ZO_EXCLUDE_DIRS` rules apply. A missing or failing zoxide never
prevents an editor or shell from opening.

Choose **by frecency** in the order (`v`, then **order**) in Repositories or Worktrees
for frequent and recent visits first. A repository takes the highest score
of its clone and worktrees, including the older layout and grouped members.
Unknown directories follow known ones; equal scores and unknown rows use
activity. While a list is in that order, the scores are read on each tab
switch and kept until the next one; otherwise zoxide is not asked. `unagit go` offers the most visited directories first
when the integration is on. The card shows how many directories zoxide
knows under your configured roots; `c` checks installation and reads it again.

## Reviewing merge requests

Press `Ctrl-R` on a merge request and unagit builds a worktree where

```
HEAD = the merge base     index = the merge base     files = the merge request
```

so the whole merge request reads as **one pending, unstaged change**:

```sh
git diff        # the entire merge request, as a single diff
git status      # every file it touches, additions and deletions included
```

`C` builds the same worktree without opening anything, for a review to read
later, or in Hunk with `D`.

Unstaged is the point. Editors draw their gutter by comparing the file against
the index, so the index has to be the merge base - then gitsigns, gitgutter,
`]c`, `:Gvdiffsplit` and `:DiffviewOpen` all work on the merge request as a
whole, with nothing to configure. Files the merge request adds go in as
intent-to-add, so they read as new files instead of vanishing into untracked.

The base is the one GitLab itself diffs against (`diff_refs.base_sha`), not the
tip of the target branch - otherwise a target that moved on would show its own
commits backwards in your diff.

Notes you type into the files survive reopening, and a force push on the other
side is picked up on the next review. `o` gives you the ordinary branch
checkout instead, when you mean to commit and push; it opens as it is, and
`p` brings it to the merge request's head.

When the author answers your comments in new commits, `L` lists the
commits with the ones you have not reviewed marked `●` and the cursor on the
oldest of them - a rebase does not fool it - and `Ctrl-R` there reopens the
review with only that commit and what follows pending. The list comes from
the server, so a repository not cloned yet is cloned only after you pick a
commit.

The same commit log opens on a repository and a worktree too, and what it
offers follows from where it was opened. `Enter` shows a commit's detail -
author, date, branches and tags pointing at it, the whole message, the files
it changed - and `Esc` comes back to the list. `D` shows the commit in Hunk,
`D` everything from it to the working tree; a commit not on disk yet is
brought first - the repository cloned, the merge request fetched - so a log
can be paged through without stopping to clone. In a clone or a worktree `C`
checks the commit out with a detached HEAD: the branch column then shows
`@<commit>` and the RMT column how far behind the branch it left it is,
and `B` - or `b` and a branch - goes back. `n` starts a branch at the commit,
`Ctrl-W` a worktree of its own, for an old state without moving the clone.
`t` puts a tag on the commit: a name, a message that makes it an annotated
tag (left empty, a lightweight one), and **Push to origin**, ticked unless
you untick it. A name a tag already has is refused - a tag is never moved,
since whoever fetched it, or a release built from it, takes it to mean one
commit. `T` lists the tags on the commit and which of them origin has:
`p` pushes one origin lacks, `d` deletes one here (origin keeps it, and the
next fetch brings it back), `D` deletes it on origin and here, after
asking. A deleted tag goes into the Activity log with the commit it was on.
`P` on a commit not pushed yet sends it to origin with those below it,
and leaves the newer ones here - what is ready goes, what is half done
waits; the question lists both. It never forces.
`e` edits the message of a commit - the newest is amended, an older one
written again and the commits after it replayed onto it. `u` undoes the
newest commit: the commit goes, its changes stay on disk to be committed
again. Both are among a commit's actions (`.`), offered only where
they can be done.
`w` opens the commit on the server, and `y` copies its id, its link, a
markdown link, or a link with text for a chat: repository, branch, commit
and subject followed by the link. `y` on a merge request or a repository
offers the same kind of line.

Space marks commits in a clone's or a worktree's log, as it marks rows in
the lists; `Esc` takes the marks off before it closes the log. With two or
more marked next to each other, `s` squashes them into one - **Squash
Commits…** among the actions: a form with their messages one after another,
oldest first, to make one message of, and the oldest commit's author. The
commits after them are replayed onto it, and what is not committed stays as
it is. A merge among them is refused.

Rewriting a commit origin already has - squashing it, editing its message,
undoing it - asks first: a force push will be needed, and anyone who built on
it has to rebase. Once done, where origin's copy stood is noted, as for
`Ctrl-R`, so `P` force-pushes with exactly that as the lease.

The log shows where origin's copy of the branch stands. A branch ahead of
it has a line under its own commits, at `origin/<branch>`; a branch with no
upstream has one where the commits some remote has begin. Once the two have
parted - after a squash, an amend, a rebase of pushed commits, or a push from
elsewhere - the log is in three parts: **only here** (a force push puts these
on origin), **only on origin**, dimmed (a force push removes these), and
**shared**. The commits only on origin can be looked at, never rewritten.
The cursor steps over the lines, and a filter hides them.

### Undoing what was rewritten

Everything unagit does to a branch's history is written down: a squash, an
edited message, an undone commit, a rebase (`p` or `Ctrl-R`, Rebase onto…),
a base set, a branch deleted. **Rewrite History…** - `H` in a commit log or
the branch manager, or among the actions of a repository or a worktree -
lists them for the repository, newest first. `u` undoes one, after saying
what will happen: the branch goes back to where it was before, and the later
changes of the same branch go back with it. After a squash or an edited
message only the history goes back - the files are the same - and after a
rebase the files go back too; what is not committed stays either way, and
when it would collide nothing is done. A deleted branch is made again where
it was, tracking what it tracked; one deleted only on origin is made again
here, to push back if you want it there. If origin already has what the
branch leaves, the question says a force push will be needed, and `P` then
asks for it with the right lease. The undo is written down like the rest, so
it can be undone in its turn. `Enter` shows the commits the branch had before
and not after, and the other way round; `D` shows what the files went
through in Hunk; `y` copies the commit before, for going back by hand.

The record is the repository's own, in its git directory, shared by its
worktrees, and refs under `refs/unagit/rewrites` keep both states so git does
not collect them. It keeps the newest 200 changes and none older than 90
days. The refs are never pushed.

Rewrite History knows only what unagit did. **Recover from Reflog…** - `R`
in a commit log, or among the actions of a repository or a worktree - is the
net under everything else: every place the branch has been, read from git's
reflog, whatever moved it there - a rebase or a reset in a terminal, lazygit,
unagit - with what moved it. `Enter` shows the commits the branch had there
and has not now, `D` the files against now in Hunk, and `u` puts the branch
back there, the files with it (what is not committed stays, or nothing is
done). Going back is written down like any rewrite, so Rewrite History undoes
it.

The same changes come to the log of the Activity screen as its local
history, beside the news from the servers; they are never counted as unseen.
`H` there narrows the log to them, and `Enter` on one opens Rewrite History
on it.

### The shelf

As in IntelliJ, changes can be put aside to come back to. **Shelve
Changes…** - `s` in the Changes dialog for the files marked there, or every
file when none is; among the actions of a repository or a worktree for all of
them - asks for a name and puts what is not committed aside, unversioned files
too, leaving the files as the last commit has them. **Shelf…** lists what is
there: `Enter` shows the files, `D` the changes in Hunk, `u` unshelves into
the checkout it was opened from and takes it off the shelf, `a` applies it
and keeps it there, `d` deletes it - which Rewrite History can undo. An
unshelve that would collide - a file not committed here too, or a change the
branch has since made to the same lines - is refused before anything moves.
The shelf is git's stash, read as a list: it is the repository's, shared by
its worktrees, and what lazygit or `git stash` put there is on it too. A
review worktree is never shelved: its changes are the merge request's.

**Move Changes to New Worktree…**, among a repository's actions, carries
work begun in the clone elsewhere: it asks for a branch name, makes that
branch in a worktree at the commit the clone has out, and moves what is not
committed there by the shelf, unversioned files too. The clone is left clean;
a step that fails leaves the changes on the shelf.

A detached HEAD is a checkout with no branch: you can commit there, but the
commits belong to no branch, and unagit will not push them - make a branch
with `n` first.

A link pasted from chat or email goes straight there:

```sh
unagit review https://gitlab.example.com/group/app/-/merge_requests/12
unagit open   https://github.com/owner/repo/pull/12     # the branch worktree
```

It asks for the passphrase as usual, opens the editor, and leaves you in the
lists when you close it. The merge request does not have to be in a selected
group.

### Finishing a review

The rest of a merge request's life is a key away too, on GitLab and GitHub
alike:

- `A` approves, after asking - everyone on it will see it.
- `M` merges. The dialog lists first what the list knows to stand in the way
  - a draft, a pipeline failed or still running, approvals missing, threads
  not resolved - and then asks whether to squash and whether to delete the
  source branch. While the pipeline runs it offers to wait for it instead
  (auto-merge on GitHub, where the repository has to allow it). The merge is
  of the head the list has seen: a push since then is refused rather than
  merged unread, and unagit says to look first.
- **Mark as Draft** (in `.`) marks a merge request as a draft, and **Mark Ready** a draft as ready.
- `a` (**Add/Change Assignee…**) lists who it can be assigned to - the
  repository's members on GitLab, on GitHub whoever can be assigned there,
  the author included. Who is assigned stands at the top, above a line, to
  be taken off or replaced at once; below it come first whom you assign
  most often, then who is about the merge requests the list shows now, then
  everyone else by name, and the cursor starts there. `space` assigns - the
  name moves above the line, the cursor with it - `x` unassigns, putting
  the name back at the top below the line, and `Esc` saves. How often you
  give merge requests to whom is counted in `state.json`, beside the
  indexes - this machine's, never in `config.yaml`.
- `s` (**Add/Change Reviewer…**) does the same for who is asked to review:
  the members on GitLab, those with push access on GitHub.
- `t` lists the labels that can be put on it - the repository's, and on
  GitLab those of the groups above it - with the ones it wears above a line,
  as the people are; `space` puts one on or takes it off, `x` takes it off,
  and `Esc` saves. The labels stand
  as pills in the `LABELS` column, after the title, and `/` finds a merge
  request by them. A pill takes its label's hue, worked out in the theme's
  own colours the way the tags' are, so a red label is a red pill in any
  theme.
- **Close Merge Request…** (in `.`, no key of its own) closes it
  without merging, after asking. Its branch stays.

After each the row is asked about again, so the list shows what the server
now has.

## Watching

What you are waiting for need not be on screen. **Watch Merge Request**,
in the actions (`.`) of a merge request or of its pipeline's jobs,
follows the merge request in the background - its pipeline whatever its
head ran, a push moving the watch on to the new one, its commits, comments
and approvals. **Watch Branch**, in those of a repository, a worktree or a
block of the worktree view, follows a branch: its newest pipeline, how far
behind its base it is, whether it is still on origin. A grouped worktree
asks which of its repositories. The row wears `◎` in every list, and on
something watched the same action is **Stop Watching**.

**Watch Local Changes**, in the actions of a cloned repository or a
worktree, follows the clone on disk instead of a server: what an agent or a
terminal does there - new commits on a branch, a branch or a tag made or
deleted - comes to Activity as it happens. What unagit does itself is not
news; it notes the refs its own git commands move in the clone's git
directory (`unagit-own.json`, there only while the clone is watched). This
news is quiet: the log, the row's mark and the tab's count, never a toast or
a notification, since agents commit often.

**Activity [4]** is what runs in the background and what waits for you,
on one screen:

- **Open** - the editors open, as cards: `e` goes to them, `h`/`l` between
  them, `Enter` back into one.
- **Watching** - how many merge requests and branches are watched, how
  many agents run and editors are open; `W`, from any screen, lists every
  watch, `x` there stops one and `X` all.
- **The list** - the watches and the agents in sections: *needs you* (a
  pipeline failed or waiting for a hand, news that wants a look, an agent
  waiting for an answer), *under way*, *quiet*. A bar at a row's edge is a
  change since your last visit. `Enter` opens a pipeline's jobs or goes to
  an agent, `x` stops watching - `space` marks several - `w` opens the
  pipeline in the browser, `m` goes to the merge request or the
  repository, `r` and `R` read one or everything now.
- **The detail** of the row under the cursor, beside the list where the
  terminal is 120 wide, under it where it is narrower but tall enough,
  and on `d` where it is neither; `Esc` closes it until `d`: how it stands now - the pipeline,
  approvals, comments, head, how far behind its base - and its story, the
  newest first, a line setting apart what came since your last visit.
- **The log** under them, everything in time with the same line, taking
  about a third of the height and never fewer than three lines; `L` goes
  into it, `Enter` on a row goes to its thing in the list, and `z` brings
  it to the front at full length. A pipeline that had finished and runs
  again - a manual job started, a job run again - is told by its job:
  *Manual job started · deploy:staging in pipeline #721566 of !5 was
  started by Jane Doe, by hand*, then *Job passed*.

Each panel names the key that goes to it in its title (`a` the list, `d`,
`L`, `e`, `W`), and the one with the focus its keys in its bottom border.
`h` `j` `k` `l` go on past the edge of what a panel holds - `j` on the
list's last row into the log, `k` on its first up to the cards - `Tab`
goes round the panels and `Esc` comes back to the list. On a card,
`.` lists what can be done with that editor; `E`, from any
screen, lists every editor open. Each
watched thing and each agent keeps its story for a month or 200 events,
under `~/.config/unagit/watch/history/`.

A watched merge request is followed for more than its pipeline: new
commits, new comments and an approval given or withdrawn are news too. A
watched branch on disk says how far it is behind its base - read from the
clone, no request - and a branch deleted on origin ends its watch. The
servers are asked once a turn about every watch at once (GraphQL), and a
watch is read in full only when something about it moved; a server short
of its rate limit is left alone until it resets, and the row says so.

What a watch reads is the lists' CI column too: a watched row's mark turns
while its pipeline runs and changes when it ends, without a refresh, and
the tab turns a mark of its own with how many run (`Activity [4] ●1`).

Every change - a pipeline that began, passed, failed, was cancelled or
waits for a manual job, a merge request merged or closed - is a toast in
the bottom right corner, the newest in the corner and older ones stacked
above, for five seconds of your looking at it - Settings › Notifications
sets how long, for each severity on its own. A toast is filled with the
colour of how it went (info, always blue, success, warning, danger),
worked out from the theme unless the theme names it (`toast.danger.background`, `.border`, `.text`, `.about`), and
headed by that severity's icon and a few words of what happened -
"Pipeline failed", "New commit in MR" - over a sentence of where and how
(`!334 has a new commit by Jane Doe: "Refill the bucket…"`) and a quieter
line with the repository and the merge request's title. It never takes the keys
from whatever you are typing. The tab counts, in blue, what came to the
Activity log since you last looked at it (`Activity [4] ●2`) - a watch's
news, a pipeline begun, an agent come to wait - and a merged or closed merge request's
watch goes. When no unagit is in front - another window, or an editor
running in unagit's terminal - a desktop notification goes out, through
Notification Centre or `notify-send`: a terminal's own notification is never
answered, and is dropped unseen when the terminal thinks its window in
front or has no leave to notify, so it is used only when chosen, or where
the system has no notifier. A notification is the toast's heading, its
repository and title, and its sentence. A terminal that does not say whether it has
focus is taken to be in front when its application is. Settings ›
Integrations › Notifications chooses the system, the terminal, or neither,
and `t` there sends a test. What became of each notification - sent, which
way, or why not - is noted in `~/.config/unagit/watch/notify.log`.

`unagit --debug` adds Settings › Debug, which fires each of these by hand -
every kind of watched news, exactly as it will come, a desktop
notification as Settings chooses, through the system or through the
terminal, each four seconds after it is fired, to switch to another
program in - and says whether the
terminal reports its focus and whether unagit counts as in front, since a
failed pipeline cannot be had when it is wanted to see how it looks.

Watching runs only while unagit does: the token is only ever in a running
unagit's memory, and there is no background service. With several open, one
asks the servers and the others read what it found, so each change is said
once; when that one exits another carries on. A running pipeline is asked
about every 10 seconds, a finished one every two minutes, to notice the next
push. What is watched is kept under `~/.config/unagit/watch/`, beside the
configuration but not in it: `config.yaml` is what you carry between
machines, what you happen to wait for here is not.

## The Board

`6` is your tasks as cards in three columns - to do, in progress, done - in
spaces of your own: per customer, per employer, per project. A card is a
title, a description, a colour to make it stand out, links and your own
comments, read in the conversation's dialog with the task's story between
them. `n` writes a task, `H` `L` move it along, `x` marks it done; a task
done leaves the board after the time set in Settings, and `y` shows every
one. A task links to what unagit knows - repositories, merge requests,
worktrees, sandboxes and their tasks - or to an address: `i` on a card, or
**Add to Task…** in the actions of whatever a list has chosen. The links
are alive, read from what the lists already know, and stay, dimmed, once
what they point at is gone; the editors and agents open in a task's
directories show on its card. `o` carries on with a task: to the editor
open in it, else into its worktree or review. Marking it done offers to
tidy up what it leaves. It is deliberately not a task manager - no due
dates, priorities or assignees. More in
[The Board](https://bitbyone.github.io/unagit/guide/board).

## The rest of it

- **One list, several servers.** Any number of GitLab instances plus GitHub,
  each with its own token, refreshed in parallel. Groups are picked with a
  granularity: a group's own repositories, or the whole tree below it.
- **A worktree per merge request**, so three half-finished reviews can sit on
  disk at once without committing anything - and they cost a checkout, not a
  clone, because they share the repository's object store.
- **Detail column** on `Enter` that follows the cursor as you move, with
  everything the API knows: reviewers, approvals, pipeline, labels, commits,
  how far behind the target it is.
- **Comments as markdown**, each a card with its author, its age and the
  line it is about on its frame, threaded the way they were written. What
  is said of the merge request as a whole comes first; a thread on code is
  one block: the lines it is about - three before, four after - from the
  version of the diff it was written on, then its comments, then GitLab's
  notes that a later version changed the line. `c` opens the conversation,
  no wider than reads well, at once - the code of a thread on an older
  version comes in behind. `j`/`k` go over the comments and the code of
  each thread, `r` replies in the thread, `c` writes a new comment, `e`
  and `d` edit and delete one of your own, `x` resolves the thread or opens
  it again, `h` hides the code or shows it again, `R` reads it all again, and `A` approves
  (it asks first - everyone sees it). `.` lists all of it, as it does on
  a list, and in an expanded file. The mouse does what the keys do: a
  click chooses a comment or a line, a double click is `Enter`, the right
  button lists the actions, the wheel moves as `j` and `k` do, a comment
  at a time, its start shown. A comment longer than 15 rows is clipped,
  what is not shown said under it, so no comment fills the view; `Enter`
  on one of the merge request as a whole shows it whole, `j` and `k`
  reading it a row at a time, and `Enter` clips it again. `y` copies the
  comment chosen as written. `v` puts
  a cursor in the comment chosen - which moves a clipped one's window, to
  read it to its end, or copies some of it: `v` again selects from there,
  `V` whole lines, the mouse by dragging; `y` copies the selection, `Y`
  the comment as written, and `Esc` goes back.
- **A file expanded** (`Enter` on a comment): the whole file at the version
  the comment was written on - or the latest, asked when they differ - the
  cursor on the comment, a mark and a count beside each line with
  comments and the comments under their lines (`h` hides them and shows them again). The
  cursor goes over the comments as over the lines, with the same keys;
  `Enter` on a note of a later change compares it, `v` switches version.
- **Comments written in unagit**: in the latest version of a file `c`
  comments the cursor's line. **Publish** starts a thread on the forge at
  once; **Save** keeps it in unagit, drawn at once, counted in `PUB` and
  published with the rest by `P`. With Incomm on, opening or syncing a
  worktree of the merge request moves it into that worktree's Incomm
  store, where it is edited in the editor like any other.
- **Filters that stick**: cloned-only, hidden repositories, sort order,
  repositories grouped by their group or subgroup and merge requests by their
  repository, plus a fuzzy filter on everything.
  `v` › server narrows Repositories, Merge requests and Worktrees to one
  configured server; all shows every server again. The choice sticks and
  appears in each list's status line. Refresh asks only the chosen server,
  keeping the other servers' caches and worktrees. A grouped worktree remains
  listed if any of its members belongs to the chosen server, and stays whole.
  In Merge requests, `v` also hides requests last updated more than a chosen
  number of days ago. "hide older than … days" accepts digits only; empty or
  `0` shows all ages again. The setting sticks, and the cached requests stay.
  Refresh still checks the list for new activity, but skips pipelines,
  approvals, threads and name lookups for requests the view hides.
- **Private repositories** carry a lock between their disk state and forge
  icon in Repositories (`p` without a Nerd Font). It means access is limited
  to members, including inherited group members, rather than to one person.
  `v` › visibility switches between all, public, private and internal, using
  the same vocabulary on GitLab and GitHub (including GitHub Enterprise's
  internal repositories). Other values reported by a server are offered too;
  unknown means the cache has not learned the visibility yet. The filter
  affects Repositories alone, keeps the cache and is saved for the next start.
- **Details show their wait.** Repository and merge request details, the
  conversation and the worktree view show an animated spinner while loading.
  Repository and merge request detail reads also appear as jobs in the main
  lists' status lines.
- **An order for each list.** `v` › **order** sorts the list on screen, and each list
  keeps its own: every one by activity or by name; Repositories also by
  edits, by size, or by remote - the furthest behind origin first, then any
  other clone out of step with it (diverged, unpushed, no upstream, a failed
  fetch), then the rest by activity; Merge requests by new commits since your
  last review, or by comments - open threads first, then all of them;
  Worktrees by edits. Repositories and Worktrees also by frecency, using
  zoxide visits. Rows that tie stay in the order of their activity.
- **Tags of your own.** Settings › Tags holds them - `oss`, `personal`, `work`,
  `private`, `fork`, `hobby` and `tooling` to start with - each a light ink on
  a deep fill, in one of sixteen colours. `t` in Repositories puts them on
  a repository; `t` in Settings › Groups & roots puts them on a whole server
  or on a group, and everything below wears them too unless it takes one off.
  They have a column of their own after the names. `f` shows only the
  repositories wearing all of the tags you pick, so each tag more narrows the
  list further; `F` shows every repository again, and `v` hides the column. The pills end rounded, which needs a Nerd Font; `s` in Settings ›
  Tags switches to half circles or square ends.
- **Favourites.** `*` stars a repository or a merge request. A flat list
  shows the favourites first, in the usual order, above a line; a grouped one
  only marks them with `★`. Favourites first can be turned off in the order
  picker (`v` › **order**). A starred merge request is forgotten once a refresh no longer
  lists it, merged or closed.
- **Who commits.** A clone otherwise commits as whoever `~/.gitconfig` names,
  and so does every agent at work in it, private repositories of a client
  included. Settings sets a git name and email in General for everything,
  and `i` in Groups & roots sets one for a server, a group or a repository
  chosen on its own; everything below inherits it, each half from the
  nearest that sets it (**Set Git Identity…**, in `.`, does it for one
  repository); the tree shows each at the end of the row that sets it.
  Unagit writes the outcome into each clone's own
  `.git/config` - at once on a save, before every open, and on each look at
  the disk - so its worktrees, editors and agents commit as that person.
  The repository's detail says who, and where it was set.
- **Instant startup.** The lists are cached on disk and only refreshed when you
  ask; nothing hits the API behind your back.
- **Your tokens are encrypted** with Argon2id + AES-256-GCM and exist in
  plaintext only in memory, for as long as unagit runs. The passphrase is asked
  for in a dialog on every start and is never read from a flag, an environment
  variable or a pipe. git gets the token through a one-shot credential helper,
  so it never reaches `.git/config` or a remote URL - or you can clone over SSH
  and keep the token for the API alone. On macOS, Settings › Security › `k`
  can remember the passphrase in the Keychain instead, where only the unagit
  binary may read it: unagit then opens without asking, and anything else
  that wants it gets a macOS dialog. After a rebuild macOS asks once whether
  the new binary may.

## Themes

Everything unagit draws with is a theme: the colours of text, borders,
fields, the selection and every state, the screen's background, and the
glyphs that say what something is (`○ ● ◐ ◉`, `◆`, `★`, `✓ ✗`, `↑ ↓`, the
borders). Settings › Theme lists them with a strip of their colours; `Enter`
puts one on at once and remembers it. From any screen, `:` › Switch Theme…
lists them too, the one on under the cursor - over a dialog as well, where
`:` offers what can be done from anywhere and `.` on a list what
can be done with its item. That list tries each theme as the cursor comes
to it: the screen behind is drawn in it, undimmed - and a dialog open over
the screen, which stays open in the colours tried - the list on a darker
background of its own, and only `Enter` keeps it - `Esc` puts back the one
that was on.

Coming back to unagit's window draws the whole screen again: a terminal
that slept, lost a display or was drawn over by its multiplexer while
unagit was away would otherwise keep the remains, since only the cells
unagit changed are sent. `:` › Redraw Screen does the same at any time.

Settings › Theme keeps how the themes are drawn in a narrower **Display**
pane beside them (under them on a narrow terminal), reached with `d`, `→`,
`Tab` or a click, and left with `t` or `Tab`: **Nerd Font icons** and **Background**, each with its values side by
side, the chosen one lit, `h` and `l` or the arrows choosing the one before or after; `n`
and `b` change them from either pane.

`b` in Settings › Theme leaves the terminal's own background under every
theme, so a translucent or blurred terminal shows through; every other
colour - text, borders, fields, the selection - still comes from the theme,
which then reads best on a terminal background close to its own. It is kept
in `config.yaml` as `terminal_background`.

Some glyphs have an icon from a [Nerd Font](https://www.nerdfonts.com) as
well - a theme gives them under `nerd_glyphs`, a plain character standing
in under `glyphs` - and they are drawn when the terminal can: Ghostty,
WezTerm and kitty bring the icons with them, and iTerm2 and Alacritty are
asked for their font. `n` in Settings › Theme turns them on or off when
that guess is wrong, and back to guessing. A few are icons only, with nothing in their
place without a Nerd Font: one before each column's heading in the lists
(`column_icons`, by the heading), the server's before a repository's name in the
lists, and the one after a worktree's count of repositories, a draft's icon in place
of the word - and of the "Draft:" its title starts with - and an icon,
muted, before each action in the action pickers, where a theme gives one
under `action_icons` by the action's name. They are drawn, never copied:
`y` and `/` see the name alone.

unagit comes with **unagit**, the muted default, which keeps the terminal's
own background so it sits quietly beside an editor, and twenty-eight that
paint a background of their own: **retro-block**, after the
[Retro Block](https://github.com/bitbyone/retro-block-theme) IntelliJ
theme, and the popular editor colour schemes - dark **ayu-mirage**,
**carbonfox**, **catppuccin-mocha**, **cyberdream**, **dracula**,
**everforest-dark**, **github-dark-dimmed**, **gruvbox-dark**,
**gruvbox-material-dark**, **kanagawa-dragon**, **kanagawa-wave**,
**monokai-pro**, **moonfly**, **nightfly**, **nord**, **onedark**,
**rose-pine**, **solarized-dark**, **sonokai** and **tokyonight-night**;
light **catppuccin-latte**, **everforest-light**, **github-light**,
**gruvbox-light**, **rose-pine-dawn**, **solarized-light** and
**tokyonight-day**.

A theme with a background of its own does not have to colour the tags'
pills: those it leaves out under `tags` are worked out of its colours -
the fill a step off its background and tinted by it, the ink as
colourful and as light as its accents, held back a little so the pills sit
in the background rather than on it, and far enough apart to read (4:1) -
so all sixteen look alike in weight and belong to the theme.

To tune one, `f` forks it: the theme under the cursor is written to
`~/.config/unagit/themes/<name>.json` with every colour and glyph spelled
out, and put on. Edit the file with unagit open beside it - each save puts
the change on at once. A save that breaks the file keeps the last good
version on and says which key is wrong; `r` reads the folder again by hand.

Your own go in `~/.config/unagit/themes/*.json`. A theme names only what it
changes and takes the rest from the one it `extends` - the default when it
says nothing:

```json
{
  "name": "midnight",
  "description": "gruvbox with a blue accent and hearts for favourites",
  "extends": "gruvbox-dark",
  "background": "#101418",
  "text": { "accent": "#7aa2f7" },
  "glyphs": { "favourite": "♥" }
}
```

A colour is `"default"` (the terminal's own), `"#rrggbb"`, a number of the
256-colour palette (`"109"`) or a colour name. Every key there is, with what
it is for, is in [`internal/ui/themes/unagit.json`](internal/ui/themes/unagit.json)
and described in [`internal/ui/themes.go`](internal/ui/themes.go): `text`,
`state`, `border`, `tabs`, `surface`, `selection`, `backdrop` (the dimming
behind a dialog), `markdown`, `chezmoi`, `tags` (each tag colour's ink and
fill), `glyphs` and `borders`. A file that cannot be used - a colour that is
not one, a glyph of two characters, a theme that extends itself - is listed
in the section with what is wrong, and the others still load.

Anything else drawn has a colour of its own under `colours`, by name -
`repositories.mr`, `worktrees.size`, `merge_requests.author` - and each
falls back on a more general one when the theme leaves it out: a list's
column on the column of every list (`column.mr`, `column.age`), that on a
base colour (`text.accent`, `text.muted`). So a theme changes a few base
colours and everything follows, and names only what it wants set apart.
Every name and what it falls back on is in
[`internal/ui/themeroles.go`](internal/ui/themeroles.go). `heat` is two
colours, the coldest and the hottest, which sizes are drawn between - from
the least a repository or a worktree takes to the most, on a logarithmic
scale - in sixteen shades worked out between them, as faded as the ends.

## Editors

Everything that opens a directory - `o`, `Ctrl-R` -
opens it in your default editor. **Open With…** and **Review With…** (in
`.`), or `O`, ask which one first. Settings › Integrations has
a card for each editor - Neovim, IntelliJ IDEA, VS Code, Zed and a custom
one - saying whether it was found: a launcher on `PATH` or in JetBrains
Toolbox's scripts folder first, then, on macOS, the application in
`/Applications`. `e` turns an editor off, and it is then offered nowhere;
`f` makes it the default, marked `(default)` in its title - with a cursor
icon under a Nerd Font - and `f` on the default leaves none. Without a default that is installed and on, every open asks,
the way Alt does. A command of your own is the Custom card's: `o` sets its
command, its arguments and whether it opens a window.

Neovim takes the terminal. With Neovim 0.12 or newer, **Ctrl-Z** (or
`:detach`) puts it aside and returns to unagit, keeping the buffers and
unsaved changes. **E** on a main list, or **Running Editors…** in `:`, lists
these editors: Enter attaches in this terminal, `x` closes, and `a`
(**Attach In…**) asks for a tab, split or window of Zellij, herdr or
Ghostty, the place chosen most often first, so `a` Enter goes there again. With unsaved changes, closing
attaches first and asks about saving in Neovim. The list shows the repository,
branch or merge request, directory, age and unsaved changes (`?` when the
editor is too busy to answer). `▣` at the start of a row marks its
directory open in Neovim, and `✦` each coding agent unagit started there -
waiting for an answer in the warning colour, at work in the accent - before
the star and what is on disk, which stay against the name. Nerd Fonts use
Neovim's and each agent's own icon. Such a row is a shade lighter than the
rest; a window editor does not count, since nothing says when its window
closes. `v` can hide the marks column.
Opening the same directory in Neovim again attaches to it. Before it is
shown, Neovim reads again whatever changed on disk while it was aside - a
review reset for a force push, a branch pulled - so its buffers and gutter
are the files as they are. Open With… still lets you choose a different editor.

Quitting unagit leaves the editors aside running. The next instance finds
them, and `unagit attach [query]` returns to one from a shell without opening
the main interface. `unagit sessions` and `unagit cd` include them too. Nothing
closes an editor because of its age. The sessions directory is private
(0700), since its sockets give access to the editor. A very long config path
needs a shorter `UNAGIT_CONFIG_DIR` to fit macOS's Unix socket limit.

Older Neovim and custom terminal editors keep the terminal until they quit.
Window editors open their own window and unagit carries on; `unagit cd` knows
about them until unagit exits. On macOS, Alt needs the terminal to send Option
as Meta (iTerm2: Profiles › Keys › Left Option key › Esc+).

## One repository alone

`unagit -s` works on the repository of a directory and nothing else - no
server, no passphrase, no lists - which makes it a git interface for any
repository, one unagit never cloned too:

```sh
unagit -s            # the repository you are in
unagit -s ~/src/foo  # or the one of that directory
```

The repository's name, its branch, its base - origin's default branch,
said so, until Set Base… records one - where that stands against origin and
what is not committed head the screen, and under them four tabs, reached
with `1` to `4`:

- **Changes** - the Changes dialog as a screen: the files not committed and
  their diffs, `x` to tick for the commit, `c` to commit, rollback, shelve.
- **Log** - the commit log: diffs, checking out, squashing, editing a
  message, pushing up to a commit, branches and tags at one.
- **Branches** - local and origin's as the last fetch left them: check one
  out with Enter, start one, delete here, on origin or everywhere.
- **Shelf** - what was put aside, to unshelve, apply or delete.

Everything unagit does with a worktree works from every tab - `p` pull, `P`
push, `C` commit, `f` fetch, `Ctrl-R` rebase onto the base, the reflog,
Rewrite History, opening in an editor - and `:` lists it all, the tab's own
actions first. A key a tab uses for itself is the tab's: on the Log, `P`
pushes up to the commit under the cursor. `R` is the exception, reading
the repository again on every tab - the Log's reflog and the Changes'
rollback are then in `:` alone. `S` is standalone's own Settings: auto
refresh, which looks every few seconds whether the repository changed and
reads it again if it did, and says `auto refresh` beside `? help` while it
is on. `q` quits.

git runs with your own credentials: without a token of unagit's to hand it,
your credential helpers and ssh agent answer as they do in a terminal.
unagit's configuration is only read - the theme, the editors - and nothing
of unagit's is written but the `standalone` section of `config.yaml`, which
its Settings keep.

## Follow it into another terminal

Opening an editor does not end unagit: it suspends itself and waits, so for as
long as something is open it knows where. Another window can go there:

```sh
unagit cd            # asks which, when more than one is open
unagit cd calling    # a search narrows it; one match needs no asking
unagit sessions      # what is open, including editors left aside
unagit attach calling # return to a Neovim left aside
```

`unagit cd` starts a shell in that directory and leaving it puts you back,
the way `chezmoi cd` does. `unagit cd --print` writes just the path, for
`ug() { cd "$(unagit cd --print "$@")" || return; }`.

`unagit go` does the same for anything on disk, open or not: a clone, a
merge request's review or branch worktree, another worktree, a grouped
worktree. It needs no passphrase - it reads unagit's index and the disk.

```sh
unagit go                  # everything on disk; / narrows the list
unagit go gateway review   # every word has to match; one match needs no asking
unagit go --print '!42'    # the path, for ugo() { cd "$(unagit go --print "$@")"; }
```

## Keys

Every form works like the lists: in NORMAL, `j`/`k` (or Tab) move from field
to field and over the buttons, the field with the focus lit in an accent, and
a button is pressed by its letter, lit in its label; `i` or Enter types into a
field and `Esc` stops typing. A form that starts with a text field opens
typing into it; while typing, `Esc` and then the letter press a button.

| Key | |
| --- | --- |
| `.` `Alt-Enter` | every action on the row, the selection or the lit block, with its key |
| `:` | every action of the screen, with its key |
| `+` | find any repository of yours, in any group, and list it |
| `1` `2` `3` `4` `5` | Repositories · Merge requests · Worktrees · Activity · Sandboxes |
| `S` | Settings |
| `/` `Esc` | fuzzy filter · leave it, clear it, close the detail |
| `Enter` | detail column, and jump into it |
| `e` | in Repositories: set the exact destination before cloning; blank restores inherited roots |
| `C` | clone without opening the editor; a merge request's review worktree |
| `o` | open the editor as it is on disk; clones only what is missing |
| `E` | running Neovims: Enter attaches here, a asks where, x closes |
| `Ctrl-Z` in Neovim | put it aside and return to unagit (0.12+) |
| `p` | update: a fast-forward, or a rebase of your work; never a conflict |
| `O` | open with what, and where: editor or agent |
| `Ctrl-R` | open a merge request for review - the change as pending edits |
| `y` | copy the link, reference, branch or directory |
| `L` | commit log: the clone's branch, a merge request's commits, a worktree's branch; `Enter` details |
| `d` `D` `C` `n` `Ctrl-W` | in the log: diff · diff since · check out · branch · worktree at the commit |
| `e` | in the log: edit the message of a commit not pushed yet |
| `t` `T` | in the log: a tag on the commit, pushed unless you say not · its tags: push, delete here or everywhere |
| `Ctrl-R` | in a merge request's log: review from the commit to the head |
| `B` | back to the branch a commit was checked out from |
| `c` `A` | read and write comments · approve |
| `M` `a` `s` `t` | in Merge requests: merge · assignee · reviewer · labels |
| `D` `B` | in Hunk: what is not committed (a review: the whole merge request) · since the base |
| `p` `U` | in Repositories: pull or rebase onto origin · every clone at once |
| `c` `P` | in Repositories and Worktrees: commit the versioned files, push with it if you like · push, asking first |
| `s` | the changes: files not committed and their diffs; `x` ticks for the commit, `c` commits, `space` marks, `R` rolls back, `A` adds to git, `d` deletes |
| `space` `Ctrl-W` | in Repositories: select several · one grouped worktree of them |
| `b` `m` `f` | branches · merge requests of this repo · limit to a repo |
| `n` | in branches: a new branch from the one under the cursor |
| `d` `D` | in branches: delete in the clone · everywhere |
| `x` `X` `v` `z` | hide · hidden list · view: order, cloned only, columns · group the list |
| `H` `v` | in Merge requests: hide the author's merge requests · view options, the hidden authors |
| `*` | star or unstar a favourite |
| `t` `f` `F` | in Repositories: tag · show only some tags · every tag again |
| `v` | what the list shows - grouping, favourites first, and in every list which columns |
| `d` `w` | delete from disk · open in the browser |
| `r` `R` | refresh the row under the cursor · the whole list |
| `?` `q` | help · quit |

On-disk markers: `○` nothing, `●` branch worktree, `◐` review worktree, `◉`
both, `⊘` hidden. In the marks column, `◎` (an eye with a Nerd Font) says
its pipelines are watched.

## Where unagit keeps its own things

```
~/.config/unagit/config.yaml      written by the Settings tab, your choices alone
~/.config/unagit/tokens.enc       sealed with your passphrase
~/.config/unagit/index-*.json     the cached lists, and what changed in the clones (index-changes.json)
~/.config/unagit/state.json       what use taught it: usual places, usual people
~/.config/unagit/sessions/        what is open in an editor right now
~/.config/unagit/watch/           what is watched, what was last seen of it
~/.config/unagit/descriptions.json  what each repository is, yours or generated
~/.config/unagit/unibox-catalog.json  what unagit named in unibox's catalog
~/.config/unagit/themes/*.json    themes of your own
```

`config.yaml` changes only when you change a setting, so it can be kept in
a dotfiles repository and carried to another machine; everything else here
is this machine's, to sync another way or not at all.

Working on unagit itself? [AGENTS.md](AGENTS.md) has the internals.
The test commands and measured costs are in [docs/testing.md](docs/testing.md).

Press `?` in a main view for contextual help: relevant shortcuts appear first
in normal text, and shortcuts for other contexts remain dimmed. Modals and
simple blocks with up to five actions keep dim inline hints at the bottom.
Confirmation dialogs accept the action letter directly (`c` cancels, `d` deletes).
In forms, use `Alt` plus the hinted letter while typing, or the letter alone
when a button has focus.

## Developing

```sh
make build            # go build -o unagit ./cmd/unagit
make test-fast        # go test ./...
make test             # the same with the race detector
make integration      # in Docker: the suite on Linux, then the real programs
```

The tests need **Go 1.26+ and git 2.38+**, and nothing else: no editor, no
multiplexer, no chezmoi, zoxide or incomm, no git identity or configuration
of yours. Every test package runs in an environment of its own
(`internal/testenv`) - a temporary home, a git configuration with an
identity of its own, and a `PATH` holding git, go and the shell's utilities
alone - so what is installed or configured on the machine changes nothing,
and the tests change nothing on it. A git too old or missing stops the run at
once and says so. `make test` adds the race detector, which on Linux needs a
C compiler too.

`make integration` runs what needs the real programs - Neovim, incomm,
Zellij, herdr - in a Docker image that has them at pinned versions, incomm
cloned from its repository and built; it needs Docker and nothing more. The
image is built on the first run and again when `integration/Dockerfile`
changes. The command ends with a non-zero status when a test failed, and
each failure is a `--- FAIL` line with its file and line.

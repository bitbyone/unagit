# AGENTS.md

Notes for whoever - person or model - works on unagit next. The README says
what it is for; this says how it is built and which mistakes have already been
made.

The name expands to *Universal Navigator Around GIT*, and that is the wider
job: reviewing merge requests is the sharpest part of it, but the tool is a
navigator over every repository the user works with - what exists, where on
disk it goes, and getting inside it. Keep both halves in mind when you add
something.

## The one hard rule

**The tokens are deliberately out of your reach.** They live encrypted in
`~/.config/unagit/tokens.enc` (Argon2id → AES-256-GCM) and the passphrase is
typed by the user into a dialog at startup. That design exists precisely so an
agent working in this repository cannot read them.

So: never print a token, never ask the user to paste one into the conversation,
never add a way to pass one through a flag, an environment variable, a file or
a pipe, and never `cat` the vault. If you need to know whether a key exists,
read its name, not its value (`cut -d= -f1`). Never weaken the passphrase
prompt "for testing".

The one exception is the user's own choice, and it is exactly this: on macOS,
Settings › Security › `k` keeps the passphrase in the login keychain
(`internal/keychain`), created by the unagit binary through the legacy
keychain API, so its access list trusts that binary alone - verified: any
other program, `security` included, gets a macOS dialog. It is off unless the
user turns it on. Do not widen it: no keychain item readable without that
dialog, no Secret Service on Linux (it lets every program of the user's read
it), no cache daemon, and never read the item yourself. Tests use a fake
store; `UNAGIT_KEYCHAIN_TEST=1` runs the one test that touches the real
keychain, with an item of its own.

The second exception, also the user's (2026-10-20): the tokens kept **for
unibox's sandboxes** (`secret.Credential`, beside the forge tokens and
never among them) are handed to whoever asks `unagit credential get
<name>` over `<config>/run/credential.sock` - while unagit runs unlocked
and holds at least one, and at no other time (`internal/credential`,
`ui/credentials.go`). That is how sbx gets them: it runs the command on
the host whenever it wants the token. The peer check refuses other users,
not other programs, so you could ask too - do not. Never hand out a forge
token through it, never let the socket outlive the process or open while
locked, never add a way to reach it without unagit running (the keychain
passphrase included), and write every handout to Activity.

## Working here

```sh
make build            # the unagit binary
make test             # go test -race ./...
make test-fast        # go test ./... while iterating; race still before commit
make cross            # build and vet for Linux, macOS and Windows, amd64 and arm64
make dist VERSION=X.Y # the Windows archives a release publishes, for Scoop
make integration      # the suite on Linux, then real Neovim, incomm, Zellij, herdr - in Docker
gofmt -l . && go vet ./...
```

Everything must be gofmt-clean, vet-clean and race-clean before a commit.

The project website - documentation and tutorials - is VitePress in
`website/` (`make website`, `make website-dev`), published to GitHub Pages
by `.github/workflows/website.yml` on every push to main that touches it.
Its look follows the Vite+ documentation, rebuilt on VitePress's default
theme in `website/.vitepress/theme/style.css`: VoidZero's own theme package
is unlicensed, so do not install it. A feature that changes what the README
says changes the matching page of `website/guide/` too, and the build
refuses a dead link, so run it.
The sandboxing is unibox, a project of its own beside this one
(`../unibox`), with its own AGENTS.md; unagit is meant to drive it through
its CLI and `--json` contract, never by importing it. The
UI package's tests run a real tview application against a simulation screen.
They run in parallel, four at a time (`parallelTests` in `ui/main_test.go`).
Timings and the fixture strategy are in [docs/testing.md](docs/testing.md);
measure an uncached run before changing the parallel limit.

A release is a tag `vX.Y` - two numbers, nothing else - on a commit of
main; a test build for the nightly channel is `vX.Y-pre.N` there, released
the same way but as a GitHub prerelease, never the latest, writing
`Formula/unagit-nightly.rb` (whole, from the tag) and
`bucket/unagit-nightly.json` and leaving the stable ones as they are. Every push and pull request runs `.github/workflows/test.yml` (Linux
with the race detector, macOS without - its runtime crashes children
there - Windows under Git's bash, and `make cross`, which builds and vets
all six platforms; read-only token); `.github/workflows/release.yml` waits
for that run of the tagged commit to have passed - it does not run the
tests again - builds the tag, checks that `unagit --version` prints `X.Y`,
and builds the Windows archives (`make dist`); only then do the jobs that
may write, running none of the repository's code, publish those archives
as the tag's GitHub release and point `Formula/unagit.rb` at the tag and
its commit and `bucket/unagit.json` (Scoop) at the archives and their sums,
and push them to main. Keep that split: a step that runs the code never
holds a token that writes, and actions are pinned by commit. Homebrew
builds from source and refuses if the tag has moved - only a build with a C
compiler has the keychain, so no compiled macOS or Linux binary is
published; Windows' archives are, for Scoop. The version is baked in
with `-X …/internal/version.Version=X.Y` (no `v`); any other build is `dev`
with its commit. Do not edit the formulas' tags or revisions, or the
manifests, by hand: change the workflow that writes them.

**Every platform.** unagit runs on macOS, Linux and Windows. What differs by
system is in `internal/platform` behind build tags - locks, whether a
process runs, handing the terminal to another program (`Exec`: replacing
the process on Unix, waiting behind it on Windows), the terminal itself
(`OpenTTY`), a rename across file systems, removing a directory another
process holds for a moment (`RemoveAll`) - never a `syscall.Flock` or a
`/dev/tty` written into another package. `GOOS=windows go vet ./...`
checks it from any machine, and `make cross` checks all six. Where a
feature has nothing to stand on - the sandbox tokens' socket without a peer
check (`credential.Supported`), Neovim put aside with Ctrl-Z, the
multiplexers, the keychain - it stays off there rather than half-working.
`sh` is not on Windows: what unagit runs through it elsewhere (holding
unibox's terminal after a failure) is `unagit hold` there. A test whose
stand-in is a shell script writes it with `testenv.WriteScript`, which
skips the test on Windows; `testenv.NeedScripts` skips one whose program
exists only on Unix.

Commit and push every finished change, in every repository you touched (unagit
and `../incomm`), without waiting to be asked: the user wants nothing left
unpushed. Never force-push. Commit messages are a sentence in the imperative
("Make a review worktree read the way a gutter reads"), then a paragraph about
*why*, not a list of touched files.

### Style

Plain English comments that explain the reason, not the mechanics - the file
you are editing shows the voice. Comments earn their place by saying something
the code cannot. No emoji, no exclamation marks, ASCII arrows in code comments
(`→` is fine in user-facing strings). Errors are lower case and say what to do
about it.

### Keep command output short

Pipe a command's output through `head`, `tail` or `grep` to what you need,
and read a large file with an offset and a limit rather than `cat`. The
UI tests print whole screens and the files here run to a thousand lines:
unfiltered, they fill the context with what nobody reads. A failing test
is `grep -E "FAIL|_test.go:[0-9]+:"` first, its screen only when that
does not say enough.

### A trap when editing

`gofmt` realigns struct tags and re-wraps nothing else, but it *does* move
things - and several times a scripted replacement silently matched nothing
because the anchor text had been reformatted since it was last read. If a
replacement reports zero matches, re-read the file rather than retrying.

## Repeated UI elements are one component

**Anything that appears in more than one place is built once and reused, so it
looks and behaves the same everywhere.** If you are about to configure a widget
a second time, stop and look for the existing way first - for a form that is
`ui/fields.go`, for styling `ui/theme.go`, for lists `showPicker`, for
confirmations `confirm`/`confirmWith`, for a form in a modal `showFormModal`.

This has gone wrong twice. A select box in the merge request form was made with
plain `AddDropDown`: its open list was an unreadable pale slab, and typed
letters went into tview's hidden search field. Settings already had the right
select (`styleDropDown`), it just was not reused. The rules:

- **Select boxes** come from `addSelect`, checkboxes from `addCheckbox`. Never
  call `AddDropDown`, `NewDropDown`, `AddCheckbox` or `NewCheckbox` outside
  `fields.go`; `TestSharedFieldsAreTheOnlyWayToMakeThem` fails if you do.
- A select ignores typed letters (arrows and Enter open it) and draws its list
  with the same selection band as every list. Every select of a form is as
  wide as the widest (`addSelect` sizes them all; tview would size each to its
  own longest option and the column ends ragged). Esc on an open select closes
  its list and nothing else: tview hands that Esc to the select, which tells
  the form it is finished, and the form cancels - so `bindFormButtons` gives
  it to the open list instead (`TestEscClosesAnOpenSelectAndNotTheDialog`). Do not "improve" one of them on
  its own; change `styleDropDown` and every select follows.
- A list to choose from is `showPicker` (or `showPickerWith` for its options),
  and it opens on the list: j/k move, Enter picks, `/` starts the filter. Do
  not open one on the filter; typed letters then vanish into a search.
  `pack` sizes it to its rows instead of most of the screen; `explain` adds
  the pane at the bottom with the `About` of the item under the cursor. The
  action pickers use both, and are the one exception to opening on the
  list (the user asked for it): `filter` opens them typing, since an action
  is looked for by name, and Esc on an empty filter closes them. So do the
  two searches of the global New Worktree… - a repository, then its
  branch - which the user asked for too (2026-12-09); their lists are
  walked as well, so Esc with nothing typed goes to the list (`walked`),
  not out. Do not give another picker `filter` unasked.
- A picker whose rows are a table - the jobs, the pipelines - lays them out
  with `pickTable` and names its columns with `pickerOptions.header`; do not
  pad columns by hand with `%-*s`. A column nobody's row fills is left out.
- A new kind of field that will be used twice goes into `fields.go` first, with
  a test, and the old call sites move to it in the same change.
- **Look at what you built.** This is a terminal UI and it can be drawn: render
  it on the simulation screen, print `screenText`, and read it before you say
  it works. Every new dialog gets a layout test at several terminal sizes
  (`mrform_layout_test.go` is the model): no field wider than its frame, the
  frame's border intact on every row, every label on screen, and
  `assertLegible` after opening whatever can open. Checking widget rectangles is
  not enough - tview draws an over-wide field past its rectangle.

## The map

| Package | What it owns |
| --- | --- |
| `cmd/unagit` | cobra commands: the TUI, `-s` standalone, `cd`, `sessions`, `where`, `keys`, `credential get`, `version` |
| `internal/version` | the release baked in at build time, or dev and its commit |
| `internal/platform` | what differs by system: file locks, process liveness, exec, the terminal, cross-device renames |
| `internal/forge` | the neutral vocabulary and the `Provider` interface |
| `internal/gitlab` | REST v4 client answering in forge's words |
| `internal/github` | github.com client, same |
| `internal/config` | `config.yaml`, instances, groups, roots, filters |
| `internal/secret` | the vault, the passphrase prompt |
| `internal/keychain` | the passphrase in the macOS keychain, when chosen |
| `internal/credential` | the socket that hands the sandboxes' tokens out while unlocked, and its client |
| `internal/index` | the on-disk JSON caches of the lists |
| `internal/changefeed` | what changed lately in every clone and worktree: the cache of their commits and work not committed, the cheap look that says which to read again |
| `internal/repodesc` | what each repository is: the descriptions, written or generated, and the `Provider` that generates one |
| `internal/draft` | comments written in unagit and saved, not yet published, until P or a worktree's Incomm takes them |
| `internal/workspace` | clones, worktrees, the review arrangement |
| `internal/gitx` | the git command line, credentials, error hints |
| `internal/session` | what is open in an editor, files named by pid |
| `internal/watch` | what is watched and what was last seen of it, the poller's lock, each instance's presence, each thing's history |
| `internal/notify` | desktop notifications: the terminals' escape sequences, the system's notifiers |
| `internal/editors` | which editors are installed, and the command that opens one |
| `internal/mux` | Zellij, herdr, Ghostty and Rex: tabs, splits and windows, pane IDs and liveness; `unagit launch` |
| `internal/agents` | the coding agents a directory can be opened in |
| `internal/chezmoi` | where chezmoi keeps the dotfiles repository, and its origin |
| `internal/keymap` | keybinds.toml: how a key is written and matched, what a terminal cannot send apart |
| `internal/fuzzy` | the subsequence matcher behind `/` |
| `internal/md` | markdown → tview markup |
| `internal/ui` | everything on screen |

In `internal/ui`: `app.go` holds the `App` and the refresh fan-out, `pane.go`
the table+filter+detail widget both lists are made of, `projects.go` / `mrs.go`
their contents, `detail.go` the right-hand column, `agents.go` / `agents_tab.go` the coding
agents, `changes.go` the Changes dialog and `diffdraw.go` the diff it draws (chroma
for the code, the theme's `diff.*` and `syntax.*` roles for the colours),
`commit.go` the commit dialog, `standalone.go` `unagit -s`,
`descriptions.go` a repository's Description dialog and its providers,
`changefeed.go` Changes - Repositories' second tab - and its look at every
copy, `diffview.go` the Changes dialog read-only as the diff viewer that
stands in for Hunk,
`unibox_catalog.go` Repos - unibox's catalog on the Sandboxes tab - and
the sync that names the list there and has each repository described,
`activity.go` / `activity_screen.go` the Activity screen - the watches and the agents, the editors open, the histories ([docs/activity.md](docs/activity.md)) - `settings.go` the whole
configuration UI, `comments.go` the conversation, `watch.go` / `watched.go` the
watches' follower and what is done with a watch, `filters.go` the shared
filters, `modals.go` the overlay machinery, `theme.go` the palette, `help.go`
the `?` screen as data.

**What a screen can do is data.** Every list, the worktree view and Settings
describe their actions as `uiAction`s (`palette.go`, the lists in
`actions_lists.go`, Settings in `settings_actions.go`): a name, a sentence
about it, the key, a rank by how often it is wanted, when it can be done,
and what it does. The name is what the action is called, the way IntelliJ
names its actions - "Open in Browser", "Branches…", "Show Commit Log", Title
Case, `…` when a dialog or a list follows - not a description ("Branches:
switch, see where they are, delete") and not a bare noun ("Browser"). The
explanation goes into `about`, which the picker shows under the list
(`TestEveryActionIsNamedAndExplained`). The
same list answers the keys and fills the two action pickers - `.`
(`Alt-Enter`) for the selection, `:` for the screen - so a key cannot do one
thing while the picker says another. A new action goes into that list, not
into a `switch` on runes; one too rare for a key gets `keys: ""` and lives in
the picker alone (creating a repository does). A key whose action
cannot be done now is still run, so that it says why; `when` only keeps the
pickers to what can be done. In Settings an action presses its own key in
the section, which keeps the behaviour where it was. `TestNoTwoActionsShareAKey`
guards the lists.

**Which key an action gets** follows rules the user set (2026-11-05), and
`TestTheDefaultKeysKeepTheRules` holds the shipped keys to the mechanical
ones. Navigation comes first: no action takes j k h l g G, Ctrl-D/U/F/B or
what every list keeps. Then the letter is the action's English name (`d`
delete, `t` tags, `L` log), the same letter for the same action on every
screen. Lower case is the local, reversible or reading form, upper case the
bigger form of the same verb - remote, rewriting, or all of them (`p`/`P`
pull/push, `r`/`R`, `d`/`D`). Ctrl only when the action leaves unagit
(`Ctrl-R` review) or its letter is navigation's, and only Ctrl-E L R W X Y,
which no terminal or multiplexer keeps (Zellij takes O T G S P N, VS Code
K P F, tmux and screen B A). No Alt at all: a Mac's terminal sends Option as
a character. A "with a choice" variant is `O` or the pickers, not Alt. A
letter may mean different things on different screens, never something
dangerous where it is harmless elsewhere. What has no good free key gets
`keys: ""`. An old key kept for those used to it goes second (`also`).

**The keys are the user's** (`keybinds.toml`, `internal/keymap`,
`ui/keybinds.go`): an action is bound by its id - its name in snake case,
or `id` where the name changes with the state (Mark as Draft) or two
names are one action (Open Checkout is `open`) - in the section of
where it is done (`scope*`: a pane's `scope`, `actionKeys`' scope,
`pickerOptions.scope`). So a key is never matched outside `matches` and
`keysMatch`, a hint or a message that names a key is written from the
bound actions (`keyHints`, `hintFor`, `keyName`), the `?` help rewrites
its keys column through `helpKeys` (a row about another place than its
heading says so with `at`), and the pickers' own keys are
`opensSelectionActions`. Renaming an action renames its id and quietly
drops whatever a user bound to it: give it `id` with the old one. The
reference of every id (`ui/keybinds.toml`, what `unagit keys` prints and
the file is checked against) is written by
`TestTheKeybindsReferenceIsCurrent -args -update-keybinds`, which fails
until a new action or key is in it. Settings › Keys (`settings_keys.go`)
writes the reference as a template, every binding commented out, and
never over a file that is there; `u` (`keymap.Update`) brings a file up to
a later release by one rule - a commented binding is unagit's, an
uncommented one the user's - so the reference's shape (a paragraph per
action, its description from `keymap.Describe`) is what Update reads: do
not change one without the other. Settings keeps its keys, and so do
dialogs without a scope.

A list in a dialog is the same idea at a smaller scale:
each of its keys (`pickKey`) has a name and an about as an action has, and
so has its Enter (`enterName`); Alt-Enter on an item lists them over the
dialog (`pageActions`, so the dialog stays). A key that opens the browser is
`browserKey`, which never closes the list (`TestBrowserKeysStay`).
A picker with marks (`pickerOptions.marks`) offers, while something is
marked, only the keys that act on the marked (`pickKey.marked`), as a
list's Alt-Enter offers `markedRepositoryActions` then: an action on one
item - its details, a branch from it, checking it out - is neither listed
nor hinted, and its key says it works on one item. A key that only makes
sense for the marked, like a squash, is `markedOnly`. `:` over
any dialog lists `globalActions` alone - what can be done from anywhere, like the theme -
never a main screen's own.

**Dialogs are a stack** (the user asked for it). Whatever is cancelled
goes back to the dialog it was opened from, and that one to its own, down
to the screen: Esc or Cancel on a form, Cancel on a question, Esc or q on
a picker, closing a message over a bare screen, giving up a wait
(`back.go`). A picker closes before what it opens, so it leaves how to
open it again as it was - cursor, filter, marks - and the next dialog
takes that as its way back; a list opened again after its own action
keeps where it went back to. A key pressed on a screen forgets it. The
action pickers (Alt-Enter, `:`) only launch, and are not part of it. Do
not wire a dialog's Cancel to a bare `closeModal` and think it done:
`showFormOn` gives a form's Cancel button and Esc the way back, and
`confirmChoices` its Cancel; a new kind of dialog takes `peekBack` the
same way.

**The mouse does what the keys do** (the user asked for it, 2026-11-06),
and `mouse.go` answers all of it: `onMouse` is tview's mouse capture and
routes every event itself. Over a list - a `Table`, a `List`, a
`TreeView`, whatever wraps one - a press puts the cursor there and nothing
more (tview's own List and TreeView run their Enter on a click), a double
click is Enter, the right button sends `mouseActionsKey`, which `opens`
takes for the selection's picker whatever it is bound to (on a tab of the
bar, `mouseScreenActionsKey`: that screen's `:`), Ctrl- or
Alt-click marks as space does, and a drag over a pane's rows marks them. A band of cards - the sandboxes, the
editors open - is a list as well (`cardsMouse`).
Everything else goes to tview as it would. unagit tells a double click
itself (same cell, `tview.DoubleClickInterval`): tview counts any two
clicks in quick succession, wherever and whichever button. A dialog in
front is all the mouse reaches (`mouseTop`, and `modalBox` consumes what
its content does not); a click beside it is Esc, pressed until it goes
(`closeFrontByMouse`). The detail column wears a close mark in its
corner (`drawCloseMarks`, the theme's `close` glyph) while the mouse is
unagit's. tview draws after a mouse event only when one of its
widgets took it, so `onMouse` draws itself - without it a click showed
seconds later. Keys a gesture stands for are pressed at once
(`pressKey`), never through `QueueEvent`, which waits for room in the
queue the event loop itself empties; and the terminal is asked for the
buttons and a drag only (`quietScreen.EnableMouse`), not every move of the
pointer - together they stalled unagit. The wheel moves a list's cursor
as j and k do (a List puts tview's scrolled view back at once), its notches
summed and applied once a frame (`queueScroll`); and what `onMouse`
answered goes on through tview as `mouseHandled`, which no widget may claim
- `modalBox` once did, and tview drew the whole screen for every notch. A
widget built on a Box asks tview's focus for its Box, not itself;
`dispatchMouse` gives it the widget drawn there instead. And `afterMouse` puts the screens' own state in
step with where a click left the keys - a pane's list, detail or filter,
Settings' halves, a form's mode - and takes them back from what has no use
for keys. A widget that keeps a state of its own about where the keys are
follows its focus (`SetFocusFunc`, as the picker's filter and the Changes
dialog do), so a click and a key cannot tell it different things. Settings
› General › Mouse turns it off (`config.MouseOn`), for a terminal's own
selection.

**A message goes where the eye is, and weighs what it says.** `flash`
(warning), `note` (info), `done` (success) and `errorf` (`say`) are the only
way to say something. A warning or an error asks for attention: it always
comes up in a small box over whatever is in front (`message.go`), headed by
its severity in its colour, and holds the keys until Esc. The one exception
is a watched pipeline's news (`watch.go`): it arrives while the user types
into something else, so even a failure is a toast (`toast.go`) in the
bottom right corner that takes no key and goes by itself, counted on the Activity
tab ([docs/watched.md](docs/watched.md)). A toast is for news from the
background alone, never for the answer to something the user did. A note or a
success is a passing word: on a main screen it goes to the right-hand end of
the status line, beside the jobs under way, until something else is said
(`a.transient`, cleared on a tab switch); while a dialog, a picker or the
worktree view is in front the status line is under the dimmed screen where
nobody looks, so there it goes to the right of that dialog's bottom edge
(`drawDialogWord`), and goes with the dialog - never a box of its own. The left of the status line is for what stays
- mode, counts, filters, the order - never for a passing word. Something
asked for and finished is `done`, not `note`; say it after the dialog it
belongs to is drawn, or it covers them.

**What is under way is a job.** Anything the user started that runs
without a dialog - a refresh of a list or of one row, fetches, the
comments' sync, a lookup - is a job (`startJob`/`endJob`, `jobs.go`), shown
with a spinner at the right of every status line, never as a count in the
summary. What starts on its own - counting new commits, measuring what is
not measured yet, the polls, reading unibox when its tab or the terminal
comes to the front - spins nothing: the user asked (2026-11-23) for a
spinner only where it is worth knowing, and one that comes and goes every
few seconds only distracts. Its row shows what it waits for, if anything.
A read from a server that a dialog waits for (a pipeline, a log, the
commits, the branches for a form) is not a job but the dialog's own wait:
`load`/`loadThen` (`loading.go`), a small box in front with a spinner and
the step under way, and the dialog opens once it has its data. A log of
`runTask` is for work whose log is worth reading - a clone, a push, a
commit, a review being set up - never for a read, where it only flashes up
and goes. A request made from a dialog that stays open -
starting a job - is not even that: `waitInDialog` says what it waits for
in the dialog's bottom edge, with the spinner, and a failure is a warning;
a log that flashes up over the dialog and goes is noise.

**A long refresh runs behind the interface.** Refreshing a whole list is a
job (`runInBackground`, `jobs.go`): no dialog, a spinner and its progress in
every list's header, the lists usable meanwhile, and a second start refused.
`runTask`'s log dialog is for work the user waits on - a clone, a push - not
for a refresh. A refresh asks the forge only about what the list shows; what
is hidden keeps what was last read (`keepExtras`).

**In Settings, h goes back to the sections whenever the content has no
use for it**, and l from a section goes in. A list or a text goes back at
once (`contentKeys`); a form goes back from NORMAL (`formBack`) and types
the letter in INSERT; the integrations go back from their first column;
the groups tree folds with h and unfolds with l, and goes back from a node
with nothing to fold. A new section follows the same rule.

Main views expose shortcuts through `?`: help keeps actions for the opening
context in normal text and dims the rest.

**The help is keys, not prose.** This has gone wrong twice: paragraphs of
explanation were added to `helpRows`, and the help became a wall of text with
empty key columns in which the keys could not be found. Every row of the help
is a key (or a column name, a marker, a path kind) on the left and one short
line on the right - nothing else. A new feature adds its keys there and its
explanation to the README. If something will not fit in one line, it is not
help text. `TestHelpIsKeysNotProse` enforces it: no row without a key, a key at
most 15 wide, a description at most 52 long; there is no `note()` any more, so
do not bring it back. Open `?` on the tab you changed and look at it. An inline hint names what can be done, never how to move: no j/k, no
scrolling or paging, no `/` filter, no plain Esc close - those are the
same everywhere, and the room is for the actions (the user asked for it).
Esc is named only where it does more than leave (Esc saves the
reviewers), and `i type` stays, since NORMAL and INSERT are unagit's own.
A message box keeps its `Esc close`: it holds every key until then.
Keep inline hints in modals and in
simple blocks with up to five actions, such as integrations. Dialog buttons
use local action letters, lit in their labels (`markKey`; coloured, not
bracketed - brackets widen the row past small dialogs). Every form has a
NORMAL and an INSERT mode (`formmode.go`, wired by `bindFormButtons` through
`showFormModalSized`): NORMAL moves with j/k/Tab and presses a button by its
letter, i/Enter types, Esc stops typing. A button has its lit letter and no
other key - no Alt variant - and the hint names exactly those letters (the
user asked for that). A form whose first item is a text field opens in INSERT. h j k l i are
no button's. The focused field is painted after the draw (`markFocusedField`),
since tview re-colours every field on each draw. Find a button by
`buttonName`, never by its label. Inline hints stay below their context
and wrap when the terminal narrows. Keep `? help` in the global status line
below all panels, including Settings; do not repeat it in panel footers.

## Decisions worth knowing before changing them

**One vocabulary.** Nothing above `internal/forge` knows whether it is talking
to GitLab or GitHub. A GitHub organisation is a group; a pull request is a
merge request. If a forge lacks something (GitHub has no subgroups, no group
wide merge request listing, no merge base), the provider makes it up out of
what the API does have - it does not leak the difference upwards.

**config.yaml is the user's choices, nothing else.** It is versioned in a
dotfiles repository (chezmoi) and carried between machines, so it must not
change because unagit was used. What use teaches - where things were
opened, the last Open…, whom merge requests went to - is `config.State`,
kept in `state.json` beside the indexes; the indexes, the sessions and the
watches are files of their own for the same reason. A new field of
`config.Config` is a choice the user made in Settings, or it belongs
elsewhere. (People counts once went into config.yaml, and the user's
dotfiles repository changed with every merge request assigned.)

**Standalone is the dialogs made screens.** `unagit -s [DIR]` works on one
repository, any repository, with no vault and no server: its tabs are the
Changes dialog, the commit log, the branches and the shelf, each the very
dialog the full unagit opens, put on a page of its own (`embedding`, on a
picker's options and on `changesPlace`) - never closed, a dialog it opens
going over it, the keys it has no use for falling to the repository's
actions (`soloScreenActions`, the worktree's own minus what needs a server).
Do not build a second Changes or log for it. The repository is a worktree
row under no server (`soloRow`), its directory held in `cfg.State` in
memory, and the configuration is loaded read-only (`config.LoadReadOnly`):
standalone writes nothing of unagit's but its own Settings (`S`), the
`standalone` section of config.yaml, through `config.SaveStandalone`,
which reads the file again and changes that section alone (the user
chose that, 2026-11-02). Auto refresh polls `gitx.Fingerprint` and reads
the repository again only when it changed and no dialog is open. `R`
refreshes on every tab (`embedding.keeps`): a tab's own action on a kept
key stays in the pickers, keyless. Without a token `gitx` leaves the
user's own credential helpers in place, so git authenticates as it does in
a terminal.

**Explicit indexes.** The lists are JSON caches refreshed only on `r`/`p`/`m`,
so startup is instant. `index.Version` goes up whenever a new field is added
that an old cache cannot have, and the UI then says a refresh would bring
something new instead of leaving a column quietly empty (that was the `COM`
column bug).

**Column widths are solved, not set.** The three main lists describe their
columns to `layoutColumns` (`columns.go`) - the narrowest each says
something at, what nine rows in ten take, what all take, a weight, when it
may be left out - and it shares the room: minimums first, then the ideals,
then the rest, a cell at a time to the narrowest column for its weight. No
list keeps an order of its own for what shrinks, and there are no width
breakpoints; a new column is a `listColumn`, not a constant in a sum. A
repository, a directory or a branch too long for its width is shortened by
what tells it apart (`shortenRepo`, `shortenPath`, `shortenBranch`), never
cut at its end. The
title alone has a measure (`titleMeasure`), for reading, not for fit.

**Refresh fans out** over groups (and, on GitHub, over repositories) with a
bounded worker count and first-error cancellation - half an index is worse
than none.

**Worktrees, not clones.** One main clone per repository; each merge request
gets `<parent>/.unagit/<repo>/<iid>-<branch>` (a real branch, for committing) and/or
`<parent>/.unagit/<repo>/review-<iid>-<branch>` (see below). Existing `.mrs` and
`.reviews` worktrees are still discovered and reused at their old paths. They share the object store, so a
second review costs a checkout. Per-worktree git config
(`extensions.worktreeConfig`) carries `unagit.mr.base/.head/.iid/.project/
.source/.target/.url/.mode`, which is how an editor - or a later unagit - knows
what a directory is.

**Grouped worktrees** put several repositories in one folder,
`<root>/.unagit/groups/<folder>/<repo>`, each a worktree of its own main clone,
with `.unagit-group.json` saying which repository each directory is (a name
cannot tell two servers apart). Space marks rows in a pane (`pane.marks`, for a
list that sets `markable`); Ctrl-W on marks makes the group. It is made whole
or not at all: every repository is cloned and fetched, then checked
(`CheckGroupMember`), and only then are worktrees added; a failure takes back
what was made. A group made with Ctrl-W always makes a branch of its own;
the selects in its form are bases, not checkouts (this was once misread and
"fixed" into a checkout filter - do not). They offer every branch but one a
worktree has out, starting on the main clone's branch. The global New
Worktree… (`groups_new.go`, id `new_worktree_of_repositories`, apart from
a repository's own) makes the other kind, each repository on a branch of
its own - one it has, or a new one from its default - the group without
one; its list of what is taken is a picker
whose keys work on it empty (`pickKey.empty`). Deleting a group keeps its
branches.
Incomm in a group: the editor's store is the group folder's, one file for every
repository, its paths under the members' folders. `incomm.Place` (a dir and a
prefix) is how a merge request's comments are read from it - `mrPlaces` adds the
group's place to the worktrees' - and `ImportAt` writes them back under the
prefix. Thread.Dir stays the group's, so a published comment's source is
recorded where it was read.
A branch unagit makes records its base in `branch.<name>.unagitBase`;
`UpdateBranch` rebases a branch onto that base only while it has no upstream -
once pushed, rebasing would need a force push. `Ctrl-R` (`RebaseOntoBase`)
does it anyway on request and notes the upstream it moved away from in
`branch.<name>.unagitRebasedFrom`; `P` force-pushes only with that as the
lease, so nothing pushed since can be overwritten. Every other force is
chosen by the user in a question - the commit dialog's Commit and Force
Push, the Force Push button of `P`'s question (`offerPush`) - and leases
origin's copy as last fetched (`UpstreamTip`), so whatever anyone pushed
since makes git refuse. A branch origin has moved past is offered Force
Push alone, never a plain push. Nothing forces without asking.

**Every rewrite is written down.** A change to a branch's history - a
squash, an edited message, an undone commit, a rebase, a base set, a branch
deleted - goes through `gitx.Rewriting` (or `DeleteLocalBranch`,
`RecordDeletion`), which records it in the repository's git directory with
refs that keep both states, and notes the force push's lease. Rewrite
History… (`internal/ui/rewrites.go`) undoes from that record, and
`logRewrites` puts each change into the Activity log as local history. A
new action that moves a branch backwards or sideways goes through
`Rewriting` too, or it cannot be undone and nobody is told. See
[docs/rebase.md](docs/rebase.md).

**What unagit moves is not news from outside.** A clone watched for local
changes (Watch Local Changes) says on Activity what an agent or a terminal
did to its branches and tags; unagit's own moves are told apart by the note
`gitx` keeps in the clone's git directory (`own.go`), written by `runEnv`
around every command that can move a ref. While one runs it is marked busy
(`markBusy`), and the watcher skips a look that reads the refs mid-command:
the ref may already have moved before the note names it, which once made
unagit's own tag news on the slower runners. A git command that moves one
outside `gitx.Git` - an `exec.Command("git", …)` of its own - escapes the
note and shows up as somebody else's doing.

**Commits are IntelliJ's, not git's.** A file is versioned or unversioned;
a change to a versioned file is committed as it is on disk, staged or not
(`CommitVersioned`, `commit --all`), and an unversioned one only when it is
chosen in the Changes dialog (`CommitPaths`: `commit --only` of exactly
those paths, the unversioned added first and taken back if the commit
fails). Nothing in unagit stages, and no count or dialog speaks of the
index. Rollback (`Rollback`) never deletes: an added file becomes
unversioned again; only `DeleteUnversioned` deletes, and it refuses a
versioned file. EDITS reads `versioned/unversioned`. A review worktree is never
committed: its HEAD is the merge base on purpose. Rewriting a commit
(`RewordCommit`) is for commits no remote has (`LocalCommits`).

**The review arrangement** is the feature the whole tool exists for, and it is
easy to get subtly wrong:

```
HEAD = merge base     index = merge base     working tree = merge request head
```

- The change must be **unstaged**, not staged. Editors draw their gutter by
  comparing the buffer to the *index*; an earlier version staged the change
  (index = head) and gitsigns, gitgutter and plain `git diff` all had nothing
  to show. `pendChange` does `read-tree -u -m <head>` then `reset` the index
  back to HEAD.
- Files the merge request **adds** are entered with `git add -N`, or they would
  be untracked and `git diff` would pass over them.
- The base is GitLab's `diff_refs.base_sha` (the merge base), never the tip of
  the target branch; with a target that has moved on, its own commits would
  otherwise appear reversed in the diff. Verified empirically, not assumed.
- Because the merge request itself is pending by design, "has the reviewer
  edited something" cannot mean "is anything unstaged". It is
  `git diff --name-only <the head we last checked out>`, and when that cannot
  be determined the worktree is left alone rather than reset.
- `Ctrl-R` in a merge request's commit log narrows the same worktree to one
  commit onwards: HEAD and the index go
  to that commit's parent, the working tree stays the head, and
  `unagit.mr.base` follows HEAD while `unagit.mr.from` names the commit (unset
  again by a whole review). "New since the last review" is `git cherry` against
  the head last checked out, so commits a rebase rewrote still count as seen.
  Narrowing refuses rather than skips when the reviewer has edits.
- `.incomm/` is the reviewer's notebook, not part of the change. Usually it
  is not committed, and then it is ignored through `info/exclude` - git
  status, lazygit and editors list untracked files, so "git diff does not
  show it" is not enough. In a repository that commits it, its tracked files
  are skip-worktree, the merge
  request's additions to it are not `add -N`'d, it is never an "own edit",
  and when the worktree follows the merge request the directory is set aside
  for the reset and put back (`setNotesAside`). A reset with skip-worktree
  files still set fails in `read-tree`, so clear the bit before resetting.

**Credentials never touch disk.** `gitx` passes a one-shot credential helper on
the command line that reads user and token from the child process environment,
so `.git/config` and remote URLs stay clean (there is a test for that). SSH is
the other option, and git runs with `BatchMode=yes` - a passphrase-protected
key with no agent therefore fails immediately instead of hanging; `hint()`
turns that, and a few other git failures, into an instruction.

**Who commits is unagit's to write** (the user asked, 2026-11-05). A git
name and email set in General, or on a server, a group or a repository
(`config.IdentityOf`, inherited a half at a time like the tags), is
written into the clone's own `.git/config` over whatever was there, so its
worktrees and the agents in them commit as that person and never as
`~/.gitconfig`'s. `unagit.identity` marks that unagit wrote it, and only
then is it taken out again when nothing is set. It is written when a clone
is made sure of (`workspace.Options.Identity`, before every open), at once
on a save (`identityChanged`), and on each look at the disk
(`applyIdentities`, remembering what each clone was given). A pass begun
earlier never writes over a later one (`identitySweep.generation`).
Standalone (`unagit -s`) writes none.

**chezmoi's checkout is the main clone, not unagit's.** When chezmoi's
origin is a repository of the list, `workspace.Options.ManagedDirectory`
makes that checkout the main clone, while the worktrees still hang off where
unagit would have cloned it (`cloneDir`). It is found at every start and
held in memory only - never in the config or the index, which are portable
and would carry one machine's path. `RemoveProject` keeps the checkout and
`SetRemote` leaves it alone. Its badge is not a tag, and must not become
one. The origin can carry a token in an https URL; show `chezmoi.Key`, never
the address.

**Changes reads a cache and looks quietly.** Repositories' Changes
(`changefeed.go`, `internal/changefeed`, `index-changes.json`) look at every
copy every `feedEvery` with two gits without optional locks (`Print`: the
refs, and the status with each changed file's time and size) and read one
whole only when that look changed. What is news goes by when unagit first
saw it (`Seen`), not by the commit's date, and a copy read for the first
time sees its commits at their dates, so a first start is no flood. A
commit two copies share is the clone's. Nothing spins: it starts on its
own. The diff viewer is the Changes dialog with `changesPlace.diff` set -
read-only, its actions narrowed (`keepActions`) - never a second dialog;
every "in Hunk" action opens it when `useHunk` says no.

**A description is the user's once they touch it.** A repository's
description (`internal/repodesc`, `descriptions.json`) is state, not
configuration: a provider writes it without being asked each time. Its
`By` names the provider; a text saved by hand is `By` "" and no provider
writes over it again until the user regenerates it, so the unibox sync
sends such a text to the catalog instead of describing the repository.
The sync (`unibox_catalog.go`, `unibox-catalog.json`) runs only when the
list - the repositories not hidden, never a view filter, or a filter
would take repositories out of unibox - differs from what the last pass
took: every repository named first, its description queued behind
all the naming, then described one at a time, each call to unibox tried twice before a
repository is marked failed; a quit leaves what was half done to finish
at the next start, not to repeat. It forgets in the catalog only what it
named there itself (`Synced.Added`).

**Editors.** Every opening action takes the editor as a parameter: nil is
the favourite, looked up at the moment it starts; its With… variant (Open
With…, Review With…, keyless, in the pickers) picks one first
(`withEditor`). Without an installed favourite every open asks -
never fall back quietly to another editor, and never look a missing one up
again by name (a test once started the real Zed that way). Add a new opening action the same way, with its With…
variant, rather than calling the favourite directly. A terminal editor
(nvim, or a custom one) gets the terminal; a window editor (IDEA, VS Code,
Zed) is only started, because its launcher returns at once.

**Sessions.** Opening a terminal editor suspends the TUI and waits for the child, so
the process knows the directory the whole time. A window editor's record
stays until unagit exits, since nothing tells unagit when the window closes. It writes a JSON file per open directory, named by pid,
under `<config>/sessions/`, removed when the editor exits and swept up later if
the process died. `unagit cd` `exec`s a shell there (a process cannot change
its parent's directory); `--print` writes the path for a command substitution,
which is why the picker draws on `/dev/tty` and never on stdout.

**Everything drawn comes from the theme.** A colour drawn is a role
(`themeroles.go`): a name, and the role it falls back on when a theme does
not name it, down to a base colour - so a theme stays short and can still
colour anything. A new colour is a new role with a sensible fallback, never
`colWarn` written into a column because it happens to look right. A colour
or a glyph is never written where it is drawn: it is a variable set by `setTheme` (`colMuted`,
`glyphDiskReview`, `styleSelected`, ...) from a theme file
(`internal/ui/themes/*.json`, the user's in `<config>/themes`). Something new
to draw gets a key of its own in `Theme` (themes.go), a value in
`themes/unagit.json` - the default must name every key, which
`TestTheDefaultThemeIsTodaysLook` checks - and a line in `colours()` or
`glyphs()` so a wrong value is named. An icon from a Nerd Font goes under
`nerd_glyphs`, with a plain character for the same key under `glyphs`: the
icon is drawn only when the terminal can (`nerdfont.go` guesses, Settings ›
Theme `n` overrides), so a glyph must read well both ways. A cell drawn by hand uses `baseStyle()`,
never `tcell.StyleDefault`, or it leaves a hole in a theme with a background.
Nothing computed from a colour may be a package-level value: it would be
computed before any theme is on. A theme is the process's, like tview's
styles, so a test that changes it is serial; `TestAThemeOfEachKindIsLegible` walks
the dialogs in the default, one dark and one light theme and catches what was
missed. The other built-in themes are only loaded and validated
(`TestEveryBuiltInThemeLoads`): walking each would add a minute to the run, so
look at a new one on the simulation screen instead.

**The theme is one pair of colours.** tview builds every interactive widget out
of `PrimaryTextColor` / `ContrastBackgroundColor` used both ways round: at rest
the dark one is the background, when active it is the ink. Both halves must
therefore be real colours - leaving one as the terminal default is what made
buttons and drop-downs invisible. Fix colour problems in `theme.go`, never by
styling one widget.

## What the tests are actually guarding

- **Legibility** (`ui/legibility_test.go`): no rendered glyph may be drawn in
  its own background colour, nor left at the terminal's default foreground on a
  background we chose. It walks the dialogs with the keyboard and focuses each
  form item in turn, because the *focused* state is the one that breaks.
- **The review worktree** matches GitLab's three-dot diff exactly, is entirely
  unstaged, keeps the reviewer's edits, and follows a force push.
- **The token** appears in no file anywhere under the clone root after a clone
  and a worktree - the test greps every byte on disk, not just `.git/config`.
- **`unagit cd`** is exercised from a second process, with a real shell, and
  must print the directory and nothing else in `--print` mode.

### Driving the UI in tests

`newTestApp` starts the app on a `tcell.SimulationScreen` against a fake API
server. Rules learned the hard way:

- Read app or widget state only through `onLoop`, which hops onto tview's event
  loop; touching it directly is a race.
- `QueueUpdate` can overtake a key event that has not been handled yet, so
  use `typeRunes` and `pressButton` when the next step needs their keys handled:
  the observed simulation screen acknowledges them after the last key's draw.
  `waitFor` and `waitGone` wait for frames, and reuse the text of a frame instead
  of reading the same cells every 20 ms. Direct `InjectKey` remains asynchronous;
  wait for the state the next key needs. `waitSelected` polls state on the loop.
  `resizeApp` draws the new terminal size before a layout assertion reads it;
  text already present in the old frame is not a resize acknowledgement.
- Ordinary fixtures advance spinner frames only when a test asks for them.
  `newAnimationTicker` is per app; the production default is real time. The
  background-refresh test uses the real ticker, the task-log test sends a tick,
  and data polling and input debounce keep their real clocks.
- `Form.SetFocus` on a non-focusable `TextView` re-enters that item's own lock
  and deadlocks tview; the legibility test skips such items, and so should you.
- Fixture merge requests need distinct `id`s (the dedupe is by id) and
  `Version: index.Version`, or the list arrives empty or stale.
- **A test never touches the user's configuration directory.** Each test's
  `Config` carries a directory of its own (`cfg.SetDir`), and everything in
  `internal/ui` - code and tests - reads paths from it: `a.cfg.VaultPath()`,
  `a.cfg.IndexPath(…)`, `config.LoadFrom(a.cfg.Dir())`, never the package
  level `config.VaultPath()` and friends, which mean `~/.config/unagit`.
  Mixing the two once wrote a test vault over the user's real one.
  `TestMain` points the usual directory at a temporary one as a second
  guard; do not remove it.
- **The tests see nothing of the machine.** Every package's `TestMain` goes
  through `internal/testenv` (`testenv.Main`, or `Isolate` in a TestMain of
  its own; `TestEveryPackageRunsInTheTestEnvironment` checks it): a
  temporary home and XDG directories, a git configuration of the run's own
  with an identity and no system file, the multiplexer and terminal
  variables gone, and a PATH holding git, go and the shell's utilities
  (`testenv.Tools`) and nothing else; a git older than 2.38 (`minGit`), or
  none, stops the run with a sentence saying so. Without a C compiler the
  keychain is left out of the build (`darwin && cgo`) rather than breaking
  it, so the tests need none. It changes the process's environment
  only and writes nothing outside its temporary directory. So a test that
  needs a program to be "installed" says so: `installed("chezmoi")` as the
  app's `findExecutable` when only what is drawn matters, a stand-in on its
  own PATH (`editortest.Install`) when the program is run. The UI
  looks programs up through `a.executable`, never `exec.LookPath`, or no
  test can stand in for them. A test of a real program - Neovim, incomm, a
  multiplexer - is a `*_integration_test.go` with `//go:build integration`,
  finds its program with `testenv.Require` (missing, it fails rather than
  skips) and runs in the image of `make integration`
  (`integration/Dockerfile`, incomm cloned and built from its public
  repository), never on the host. Ghostty and the keychain are macOS's and
  stay opt-in by their variables.
- Stand-in programs are written with `testenv.WriteExecutable`, never
  `os.WriteFile`: on Linux a child forked while the file is open for
  writing makes running it fail with "text file busy". A test waits for the
  state its next step needs, not for text that may already be on screen or
  gone for another reason - a glyph two marks share, a heading the filter
  hid - and keys it presses with `InjectKey` are waited for the same way.
- Every test calls `t.Parallel()` unless it changes process state: `t.Setenv`
  (a fake binary on `PATH`), a package variable it swaps (`passphraseStore`,
  `copyToClipboard`, `pickerStarted`), or it measures time (the debounce).
  Those stay serial and run before the parallel ones.
- Under parallel load a screen can take seconds to catch up. Waits allow up to
  `patience` and end the moment their condition holds; never `time.Sleep`
  and then assert. And wait for the state the next key depends on, not for
  text that was already there before it - a title still showing under a
  closing log, or a hint two cards share.

### tview quirks already paid for

- A masked `InputField` leaves residue after `SetText("")`; toggle the mask off
  and on (`clearMasked`).
- `Box.DrawForSubclass` fills its rectangle with spaces, so a centring Flex
  erases the background you were about to dim. `modalBox` draws nothing of its
  own and `dimArea` darkens what is beneath.
- **Modals stack, and dimming must not.** Every modal dims what is under it,
  and a second one (a message over a dialog, a picker over the worktree view)
  once dimmed it all again: our colours went darker twice while the
  terminal's own ink stayed at its fallback grey, and the screen looked
  inverted. So each cell is dimmed once at most: the lowest modal dims the
  whole terminal, tabs included, and each one over it dims only the dialog
  it stands on (`quietScreen.dimmed` and `.under`, reset on Show).
- A draw function is handed the **outer** rectangle and must return the
  **inner** one; returning it unchanged makes tables overflow their border.
- A `DropDown` feeds every typed letter into a hidden search field, and a fresh
  one is drawn in the theme's colours, which here paint text in the background's
  own colour. Use `addSelect`, never the bare widget.
- An `InputField` or `TextArea` given a fixed width wider than the room left
  after its label is drawn over the modal's frame (its rectangle is right, the
  drawing is not). Give a field in a modal width `0` so it fills what is left,
  and choose the modal width with `showFormModalSized`.
- **Nothing may be drawn while an editor has the terminal.** tcell empties
  its cells on Suspend but keeps its size, and a Show then loops for ever
  holding the screen lock, so the Resume after the editor never returns and
  unagit hangs on the shell prompt. Background loads redraw at any time, so
  the screen is wrapped (`quietScreen`, `screen.go`) to drop Show and Sync
  between Suspend and Resume. Hand a screen in with `App.SetScreen`, never
  `tv.SetScreen`, or the wrapper is lost.
- **A table paints a cell's background over its text.** The selection band
  and a row's own background (a marked row's) both repaint every cell of the
  row, so a tag's pill on it lost its fill and became plain text between two
  coloured ends - this went wrong twice, first with the cursor, then with
  the marks. Pills, and anything else that must keep its colours on a
  painted row, are drawn again after the table, from `keptTable`: `markup`
  for the cursor's band, `banded` for a row with a background of its own.
  Give a row a background and you must give its pills a `banded` markup on
  that background (`tagsField` does). `TestTagsOnRepositories` checks the
  pill plain, under the cursor, marked, and both.
- The `u` (underline) style flag is broken in this version: setting attributes
  afterwards loses the bit but keeps tcell's underline, so everything after a
  link came out underlined. Links use colour only.

## State of things

The code is complete and green as of the last commit. What is left is the
user's to do, not the repository's: load the SSH key into the agent
(`ssh-add --apple-use-keychain ~/.ssh/id_rsa`) if cloning over SSH, and issue a
GitHub token with `read:org` for organisations to appear.

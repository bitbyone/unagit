# Repositories

Repositories (`1`) lists every repository of every server and group you
picked. These are the keys you will use most.

## Getting in

| Key | Does |
| --- | --- |
| `o` | open your editor in the clone, as it is on disk. Only a repository not cloned yet is cloned first. |
| `O` | open with what, and where: an editor or an agent |
| `C` | clone to disk without opening anything |
| `O` | **Open…**: what, with what and where, in one form |
| `w` | open the repository in the browser |
| `y` | copy its link, a markdown link, its directory |

`o` fetches nothing and pulls nothing: the list already says where
everything stands, and `p` updates it first when you want that. `Ctrl-C` is
left to end unagit, as it ends any program in a terminal.

## Keeping it current

| Key | Does |
| --- | --- |
| `p` | update the clone: a fast-forward when nothing of yours is in the way, a rebase of your commits and edits onto origin when there is |
| `U` | the same for every clone at once |
| `R` | fetch every clone in the background, and read the pipelines |
| `r` | the same for the row under the cursor |

If an update would conflict, because your edits touch a file origin changed or
your commits clash with origin's, `p` refuses and leaves the clone exactly as
it was, for you to sort out by hand. `U` passes over clones without an
upstream and names the ones it left alone.

## Changes: what was done lately

`N` shows **Changes** in place of the list, `1` the list again - `]` and `[`
do too: what changed
lately in every clone and worktree on disk, newest first - each one's
commits, and what it has not committed yet - so what agents did while you
looked elsewhere is in one place.

It is a cache, kept current behind the interface: every copy is looked at
every few seconds, cheaply, and only one that moved is read again. What came
since you last looked stands above **since your last visit**, as on
Activity, and is counted after **Changes** in the panel's title,
`Changes [N] ●3`, while the list is shown.

| Key | Does |
| --- | --- |
| `Enter` | the commit's message and files, or the files not committed |
| `s` | the diff: a commit's in the diff viewer, read-only; work not committed in the Changes dialog |
| `o` | open the clone or the worktree in your editor |
| `L` | its commit log |
| `y` | copy the commit's id |

A commit no remote has yet wears `↑`.

## Working in the clone

| Key | Does |
| --- | --- |
| `b` | the branches. See [Branches](/guide/branches). |
| `s` | **Changes**: the files not committed and their diffs. See [Changes and Commits](/guide/changes). |
| `c` | commit the versioned files as they are on disk |
| `P` | push, after showing what goes |
| `n` | a merge request from the branch the clone has out, pushed first if origin lacks it |
| `L` | the commit log. See [The Commit Log](/guide/commit-log). |
| `J` | the pipeline's jobs. See [Pipelines](/guide/pipelines). |
| `m` | that repository's merge requests |
| `D`, `B` | the changes in [Hunk](/guide/incomm-hunk): what is not committed, or everything since the base |
| `i` | its description: write it, or `g` has a provider generate it |

## Descriptions

A repository can have a description of unagit's, beside the forge's own,
shown in its detail with who wrote it. `i` (**Edit Description…**) opens
it: type it and save, or press `g` (**Generate**) and a provider writes it
into the field - unibox's agent, which reads the repository in a sandbox,
while the dialog's edge spins; with more than one provider you choose.
Saved, it also goes to [unibox's catalog](/guide/sandboxes#repos-unibox-s-catalog)
where that names the repository. What you write or edit is yours: no
provider writes over it unless you ask it to regenerate.

## Creating a repository

**New Repository…** (`:` in Repositories) asks where, one of your
groups or a subgroup, and for its name, description, visibility, first branch,
a README, a license and a `.gitignore`. It is created on the server, cloned at
once and listed with the cursor on it.

**New Repository from Folder…** (`:` in Repositories) starts from a directory
on disk, with or without git, and creates its remote repository. Existing
history is kept; the current branch is published, with other branches and tags
when selected. Uncommitted and ignored files stay local.

After publishing, **Keep here** remembers the checkout where it is, without
changing `config.yaml`, and **Move** moves the whole folder to the configured
destination, edits, stashes and local history included. A failed push reuses
the remote already made; no retry force-pushes or deletes a remote repository.

## Starred repositories

With a GitHub account, `:` › **View Starred Repositories…** lists what you
starred, with its language and stars. `Enter` reads the README, `C` clones it.
A repository cloned from there joins Repositories with a star badge saying
where it came from.

## Sizes

`SIZE` is what a clone takes on disk with all its worktrees. It is measured
behind the list at the start and as the last step of `R`, or on its own by
`:` › **Measure Sizes Again**. With `SIZE` hidden and the list not ordered by
size, nothing is measured.

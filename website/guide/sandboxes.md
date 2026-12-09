# Sandboxes

[unibox](https://bitbyone.github.io/unibox/) runs coding agents in Docker
Sandboxes. A team describes a sandbox in its own repository as sbx files; an
**env** names them, the **sandbox** is what sbx makes from it, and a
**task** is a set of your repositories in it with an agent at work.

unagit is a UI over unibox: the **Sandboxes** tab, `5`, and **Sandbox
with…** wherever there is something to work on. Everything shown is
unibox's `--json`, and everything done is a unibox command. The tab is on
while `unibox` is on `PATH`; without it, it is grey and `Enter` there sets
unibox up.

![The Sandboxes tab: the sandboxes, the tasks with the detail of one, the envs](/shots/sandboxes.svg)

## From anywhere

On a repository, marked repositories, a worktree, a grouped worktree or a
merge request:

- **Sandbox with Claude Code in platform…** - the sandbox of unibox's
  context, asking only where the agent runs.
- **Sandbox with Claude Code…** - asks which sandbox only when more than
  one has the agent; one not made yet is made on the way.
- **Open in Sandbox…** - asks for everything.

A clone is **mounted**: the agent works on your files as they are. A
worktree, and each repository of a grouped one, is **cloned** in the
sandbox at its branch; so is a merge request, on its source branch, with
nothing needed on disk. Marked repositories go into one task together:
mounted while every one is cloned, else all cloned from the forge. Typing finds each agent in each place:
**Sandbox with Codex in Zellij Tab**.

In the sandbox each repository gets a directory named after it; one unibox
would not take as a name - `aedi.nvim` - goes in as `aedi-nvim`. unibox
takes the task it last made for the same repositories on the same branches;
while an agent is at work in that one, unagit offers to **Go to Agent**, or
to **Start New Task** beside it, named after it - `gateway-2`.

**Add to Unibox Index…** on a repository names it for unibox's tasks; on
marked repositories it names them all, asking which index and when once.

## Setting up from a repository

**Unibox Init…** on your team's repository of sbxenv files lists every
`*.sbxenv.yaml` in it, each marked **new** or with the env unibox already
made of it. `Enter` sets up the file under the cursor; `i` every file, or
only the marked ones (`space`). What follows is `unibox init` itself in
this terminal - sbx's sign-in, your values, the tokens, the sandboxes - so
the questions are always unibox's own; afterwards the step-by-step setup
(`I`) says what is still missing. A repository that is not cloned yet is
cloned first: by unagit where it keeps its clones, or by unibox under its
own data directory, which `unibox env update` keeps current.

## What is missing

The tab counts, from every screen, what stands between the sandboxes and a
start: `Sandboxes [5] !2` - an env that does not load or wants a value of
yours, a sandbox older than its env. That last one only unibox's doctor
can tell, so unagit asks it when you open the doctor (`D`), and right
after a pull moves the team's repository an env is read from: the env
then reads **env changed**, and unagit offers to recreate its sandbox.

A clone that a task mounts is the agent's work as well: **Delete from
Disk…** names the task in its question, first when a session of its agent
is open.

## The context

The sandbox unibox works in when not told is on the tab bar, inside
**Sandboxes [5]** and quieter than its name, on every screen. unibox is
read again when the tab or the terminal comes to the front; `R` reads it
at once. `u` on a
sandbox or an env makes it the context; `c` on the Environment panel clears
it.

## The tab

| Panel | Key | |
| --- | --- | --- |
| **Sandboxes** | `B` | a card each: running or stopped, its agents, its tasks |
| **Environment** | `e` | the context, the default env, unibox's switches, the tokens sbx keeps |
| **Tasks** | `t` | every sandbox's tasks, **active** while an agent has a session in it |
| **Envs** | `N` | each env, its sandbox, what it still lacks |
| **Log** | `L` | every command given to unibox, and what it said |

On a task `r` resumes its agent, `a` with another, `s` opens a shell, `i`
shows what the agent is told. **CREATED** says when each task was made;
`Ctrl-L` locks a task against removal - forced, with its sandbox, when its
session ends - and it wears a red lock until `Ctrl-L` unlocks it. A task at work shows under **WHERE** the
terminal its agent runs in, where unagit can tell: a Rex block is found by
the process unibox runs it in, whether unagit or a shell in Rex started it,
and a tab or split unagit opened is known. `f` (**Go to Agent**) brings it
forward, and so does `r` rather than starting it twice. On a sandbox `n` starts a task - **New Sandbox Task…** in `:` from any screen, in the
context's sandbox: Space marks its repositories, then a form takes its
name, branch, checkouts, push and agent. `p` `f` `M`
are its ports, network and resources, `C` recreates it. On an env `V`, `K`
and `p` are your values, its tokens and its ports; among ports `a` names
one of yours and `d` forgets it. `U` is unibox's settings, `D` its doctor,
`I` setting up step by step. `?` has every key.

## Repos: unibox's catalog

The tasks share their panel with **Repos**: `P` shows it (`]` too), `t` brings the
tasks back. It lists unibox's catalog of repositories - what its tasks are
given by name - with who names each (**team** or **yours**), for which
envs (**every env** for one named for all) and what it is. The detail has
the rest: the team's description and yours, the address, the role and
the ref, what unagit did with it. `o` goes to the repository in
Repositories, `i` edits its description, `w` opens its page.

| In `:` | Does |
| --- | --- |
| **Index All Repositories** | name every repository of your list in the catalog, for every env, and have each described - again whenever the list changes; a repository you cloned is told to unibox as its checkout, which its tasks mount rather than clone |
| **Regenerate Descriptions** | have unibox's agent describe again every repository unagit named, one after another |

Indexing names each repository by its address (`unibox repo add -g`) and
has unibox's agent read it in a sandbox and write what it is (`unibox
repo describe --ai`): every repository is named first, so the whole list
stands in the catalog at once, waiting `⧗`, then each is described in
turn; the description goes to unibox's
catalog and to unagit's alike. A repository you described yourself keeps
your words, which go to unibox instead. Nothing runs again until the list
gains a repository - which is named and described - or loses one, which
unagit forgets in the catalog if it named it. A hidden repository has left
the list; a filter has not.

A repository unagit named wears `⟳`, one still waiting for its
description `⧗` - its description column says so. One whose description fails - unibox
without access to it, a sandbox that is not there - is tried once more,
then marked with a red `!`, and its detail says why; **Regenerate
Description** on it tries again.

## Your configuration

`Y` lists everything you said to unibox beside the teams' files, a tab for
each kind: **Settings** (and your instructions), **Values**, **Ports** and
**Repositories** - each for every env, an env repository's envs or one
env - the **Tokens** sbx keeps and the sandboxes' **Network** rules. `Tab`
or a tab's number goes to another; `Enter` opens the dialog where one is
managed, `a` adds one, `d` forgets it where it was said.

What sbx or unibox asks for - approving an env, a token - is asked in this
terminal; unagit never sees a token unless you keep it in its vault.

## Tokens kept by unagit

`t` on a token of an env keeps it in unagit's encrypted vault instead of
sbx's store, and has sbx get it with `unagit credential get <service>`,
answered by the running, unlocked unagit over a socket of its own. Closed
or locked, there is no socket. Every handout is in Activity; a forge token
of unagit's is never one. Keep tokens there narrow: any program of yours
can ask while unagit runs.

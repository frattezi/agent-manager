# Agent Manager

The product is Fractory Manager in this fork; Fractory is the separate factory that raises
Runs. [docs/names.md](docs/names.md) holds the names and the binary.

The workspace a person runs their AI coding CLIs in: it owns the sessions, shows
what each agent is doing, and hands the terminal over when they want to drive one
directly. This glossary fixes the vocabulary for those concepts; it holds no
implementation detail.

## Language

**Session**:
One agent process the manager owns, running a single CLI in a single place in the
workspace.
_Avoid_: Agent, window, instance, tab

**Pane**:
The region a Session's CLI draws into, and the only surface its own output appears on.
_Avoid_: Terminal, screen, buffer

**Frame**:
The complete picture the manager presents at one moment, composed as a whole rather
than patched in parts.
_Avoid_: View, screen, render, draw

**Preview**:
A read-only look at a Session's Pane shown beside the workspace, so a person can see
an agent's state without leaving the list.
_Avoid_: Thumbnail, snapshot, peek

**Rebuild**:
Building the fork's own main branch, installing it over the running binary and handing
over to it, without leaving the manager and without disturbing the Sessions it owns.
_Avoid_: Update, reload, refresh, restart

**Update**:
Replacing the running binary with a published release fetched from GitHub. A Rebuild
builds the owner's own code; an Update installs someone's release.
_Avoid_: Upgrade, rebuild

## Driving a session

The two ways a person reaches a Session's CLI. They are different concepts, not two
settings of one concept, and they behave differently under load; naming them
precisely is the point of this section.

**Attach**:
Handing the whole terminal to a Session, so the person is talking to the CLI itself
and the manager is not between them.
_Avoid_: Full screen, open, enter, attached mode

**Focus mode**:
Typing into a Session from inside the workspace, with the manager still on screen and
relaying what the person types.
_Avoid_: Inline mode, interactive preview, focused preview, editing the preview

**Agent Surface**:
A screen an agent asked for rather than one the manager composed: the agent describes what the
owner should see or decide, and the manager draws it. It is never painted inside a Session's
Pane, which belongs to that Session's CLI.
_Avoid_: Surface, widget, card, A2UI surface, agent UI

**Overview**:
What the manager shows for a section of the rail as a whole, rather than for one of its rows: a
read-only summary of that section's things, composed from what is already recorded. It is never
written by an agent; what was done is told by the work that did it.
_Avoid_: Dashboard, summary, report, stats page

## Usage

**Login**:
One CLI signed in under one environment profile, written as the tool and the profile together
(`claude@work`); a CLI started under no profile is its own Login. Usage belongs to a Login, so
two Logins of the same CLI are counted apart.
_Avoid_: Account (Fractory's word for whose subscription pays: work or personal), user, identity

**Usage Window**:
A period over which a provider meters a Login, with the share of it used and the moment it
resets. Which windows exist is the provider's to say.
_Avoid_: Quota, rate limit, budget, cap

**Reading**:
What a CLI last reported about a Login's usage, and when it reported it. A Reading ages; it is
never refreshed by guessing.
_Avoid_: Current usage, live value, poll

## Automations

**Automation**:
A stored configuration that starts work on a schedule, without anyone asking. It names
where the work runs, which CLI runs it, and under which environment, and it is owned and
remembered by the manager rather than by the tool it starts.
_Avoid_: Job, cronjob, task, routine, hook, trigger

**Agent Automation**:
An Automation whose work is given to an agent as a prompt. The agent works alone and nobody
talks to it while it runs.
_Avoid_: Chat automation, prompt job, conversation

**Script Automation**:
An Automation whose work is a command: it runs, it ends, and what it printed stays readable
afterwards.
_Avoid_: Shell job, command task, bash hook

**Debug Session**:
A session the owner starts from a finished Automation Run to look into what it did. It runs
where they are, not where the Automation ran, and it begins knowing which Automation produced
the run it is asked about.
_Avoid_: Handoff, retry, attach

**Mode**:
The level of human oversight the work requires, either Work or Personal. Fractory fixes a
repository's Mode; an Automation carries its own, because one repository can hold both Work
and Personal Automations.
_Avoid_: Profile, environment, account

## Agents reaching each other

Sessions in one workspace coordinate by messaging each other. The words below separate
a message that expects nothing from one that expects an answer, and a Session that was
merely started from one that owes a result.

**Message**:
One item in a recipient Session's inbox, typed into that Session once its Pane is at
rest. The unit of everything in this section: a Tell, an Ask and an Answer are all
Messages differing in what they carry.
_Avoid_: Notification, event, ping

**Tell**:
A Message that expects nothing back.
_Avoid_: Handoff, fire-and-forget

**Ask**:
A Message that expects an Answer, and so opens a Thread. Asking does not oblige the
sender to wait; an Ask nobody waits on is delivered like a Tell.
_Avoid_: Question, request, query

**Answer**:
A Message replying to an Ask on its Thread. Alone among Messages, an Answer can be
taken by the asker's waiting call and returned as that call's result, in which case it
never reaches a Pane.
_Avoid_: Reply, response, result

**Thread**:
The identity shared by an Ask and the Answers to it. What makes "answered" a fact
rather than an inference, and what a waiting Session waits on.
_Avoid_: Conversation, channel, topic

**Coordinator**:
A Session that dispatched another. Not a role a Session holds but a relation between
two: the same Session is a Coordinator to those it dispatched and a Worker to whoever
dispatched it.
_Avoid_: Parent, supervisor, orchestrator, manager

**Worker**:
A Session that was dispatched and owes its Coordinator a Result. A Session started
without that obligation is just a Session.
_Avoid_: Child, subagent

**Dispatch**:
Creating a Worker with the obligation to report a Result, on a Thread minted for it.
Distinct from starting a Session, which carries no obligation.
_Avoid_: Spawn, fork, delegate

**Result**:
What a Worker owes its Coordinator: one summary the Worker writes, and the facts the
manager assembles itself. It travels as the Answer on the Dispatch's Thread, and a
Worker that dies has one written for it.
_Avoid_: Report, output, return value

**Task**:
One item on the shared list, which any Session may create and any may claim, and which
may depend on others. A Task is the work; a Thread is a conversation about work.
_Avoid_: Job, issue

**Reservation**:
An advisory, expiring lease a Session holds on a path, so Sessions sharing a checkout
can see who is editing what. Never enforced against a writer.
_Avoid_: Lock, mutex

## Fractory Runs

**Ticket**:
One unit of work recorded in a ticket source, which the factory raises Runs for. A Ticket is
work the factory owns; a Task is work the Sessions share.
_Avoid_: Issue, card, story

**Run**:
One attempt by the factory at a Ticket: it is raised, it works on a branch of its own, and it
ends done, failed, or waiting on a human.
_Avoid_: Build, job, execution, attempt

**Stage**:
Where a Ticket stands in the Runs section, read from its latest Run: needs you, failed,
running, queued or finished. A Ticket has one Stage, and the section lists Tickets by it.
_Avoid_: Status, state, bucket, column

**Activity**:
The step a running Run is on, as Fractory wrote it on the Run. The manager draws the name it
is given and keeps no list of its own.
_Avoid_: Phase, stage, step name

**Recovery Run**:
A Run Fractory starts by itself after a failure an agent can fix. Its Ticket stays under
running while one is possible, and never counts as needing the owner.
_Avoid_: Retry, re-run, auto-retry

**Project**:
The repository a Run's work belongs to. One owner has many Projects; neither the owner nor the
forge is part of a Project's name.
_Avoid_: Repo, repository, workspace, codebase

**Run Title**:
The one-line, human-readable description of what a Run is doing, written for someone scanning a
list of them. It belongs to the Ticket the Run was raised for.
_Avoid_: Task description, summary, slug, branch name

**Ticket Snapshot**:
What the ticket source said about a Project's Tickets at one moment, recorded by the factory so
the manager can show Tickets without asking the tracker itself. It is a reading, never the truth:
it carries the instant it was taken, and it is always behind the tracker.
_Avoid_: Ticket cache, index, mirror, sync

**Ticket Ref**:
The identifier a ticket source gives a Ticket, carrying the forge, the owner, the Project and
the number. It identifies a Ticket; it is not what a reader is shown.
_Avoid_: Ticket id, ticket key, ticket name

**Blocker**:
A Ticket another Ticket declares it waits on. Until its blockers are done, the factory holds the
Ticket, or starts it on top of its one blocker's unmerged work.
_Avoid_: Dependency, parent, prerequisite

**Stack**:
A Ticket's work started on top of its blocker's unmerged work rather than the Project's base, so
it can never land before its blocker.
_Avoid_: Chain, stacked diff

**Blocker Tree**:
The Tickets of one Project that have a blocker or are one, drawn with each Ticket under the
Tickets it waits on. A Ticket waiting on two blockers appears under both.
_Avoid_: Dependency tree, dependency graph, chain

**Followed Pull Request**:
An open pull request in a Project that the owner either authored, a Run's included, or was asked
to review. The manager shows it without being told to; the owner can hide one, never add one.
_Avoid_: Tracked PR, watched PR, my PRs

**Pull Request Snapshot**:
What the forge said about a Project's Followed Pull Requests at one moment, recorded by the
factory so the manager can show them without asking the forge. Like a Ticket Snapshot, it is a
reading, never the truth, and it carries the instant it was taken.
_Avoid_: PR cache, PR index, PR feed

**Session Mark**:
A named activity a Session's row shows for exactly as long as the command that set it still runs.
_Avoid_: Tag, label, flag, badge

**Babysitting**:
A Session driving a Project's unfinished Tickets through to merged, one at a time, shown by its
babysit Session Mark.
_Avoid_: Watching, chasing, shepherding

## Bots

**Bot Profile**:
A reusable configuration the owner can start an agent from: who it is, what it specializes in,
which CLI and model it runs on, how it is shown, and where it remembers. It is configuration the
manager stores, not a process; starting one costs nothing until a Bot is spawned from it.
_Avoid_: Bot config, template, persona, role, preset

**Bot**:
One live Session spawned from a Bot Profile, which the owner talks to. Several Bots may run from
one Profile at once, each attending to something different, and they share the Profile's memory.
_Avoid_: Agent, instance, assistant, worker

**Specialization**:
What a Bot Profile knows that a plain Session does not, held as a committed skill rather than as
text in a configuration field, so it is reviewed and versioned like any other code.
_Avoid_: Personality, prompt, instructions, character

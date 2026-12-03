# Spec 0015: Runs by stage, and one answer to what needs you

Status: accepted (2026-12-03). Vocabulary: [GLOSSARY.md](../../GLOSSARY.md).

## Goal

The Runs section lists Tickets in queue order. On the owner's factory on 2026-12-03 that put 18
queued rows first, the three running Runs among them, and the four rows that needed the owner
last, below the fold of a 150x40 screen. Nothing in the header said they existed. A running row
said only "running"; a failed row gave no cause, no age and no Project. The header, the Overview
and the metrics card gave three different counts, because the Overview counts every Run a Ticket
ever had: 87 failed or needs-human Runs in the registry were 9 Tickets, and 2 of those were real.

The owner wants the screen to say what matters when it matters. The Runs section groups Tickets
by stage with what needs the owner first. A running Run says what it is doing. A failure says
what it failed on. One count, the same everywhere, says how many things are waiting on the
owner across the whole rail, and one key goes to the next of them.

## Non-goals

- **Deciding what recovers.** Fractory starts Recovery Runs
  ([Spec 0011](https://github.com/frattezi/fractory/blob/main/docs/specs/0011-a-quiet-factory.md)).
  The manager draws them and starts nothing.
- **Remapping keys.** `.`, `a`, `R` and `space` keep their meanings on every row.
- **Moving the solved mark.** It stays the sidecar it is.
- **A fixed list of stage names.** An Activity's name and steps are read from the Run record.
- **Reordering or hiding rail sections, the keys card, Settings grouping, Bots.**
- **Consolidating shipped feature pages on the canvas.** `consolidate-design` does that after
  this ships.

## Solution

**Stages.** The Runs section groups its Tickets under five headings, in this order: Needs you,
Failed, Running, Queued, Finished. A heading with no Tickets is not drawn. Queued and Finished
start folded; a folded Queued line names the Projects waiting and the Ticket that starts next.
Each heading folds and unfolds with the keys and the click a group uses.

**What a row says.** Every Run row names its Project when the section holds more than one, and
its Ticket. A row under Needs you says how long ago the question was asked. A row under Failed
says the Failure Kind and how long ago. A row under Running says the Activity and, when the Run
declares its steps, a track with one pip per step. A Run that is a Recovery Run, and a failed
Run whose recovery is not spent, sits under Running with its own glyph and "recovering 1 of 2".
It is never red and never counted as needing the owner.

**What leaves by itself.** A needs-human Run the owner has answered leaves Needs you at once. A
failed or needs-human Ticket whose Ticket is done in the Ticket Snapshot is Finished.

**One count.** A Ticket is counted once, by its latest Run. The section header, the Overview
and the metrics card read the same count; where the metrics card shows Run history it is
labelled as history.

**The header chip.** The header shows how many rows need the owner across Sessions, Runs, Pull
Requests and Automations, split into waiting and failed, or "nothing needs you". A click on it,
or its key, moves the cursor to the next such row, unfolding what hides it, and wraps.

**Banners.** A Run that newly needs the owner, or newly fails with its recovery spent, raises the
banner a waiting Session raises, under the same setting.

**Computer usage** starts folded to one line.

## Design

[runs-by-stage-v1](https://claude.ai/artifact/8DSHa7tSWzKCEyZ4pjSdxo#page-runs-by-stage-v1) on
the design canvas: seven full screens, from today's rail through arrival, a running Run, a
recovering Run, a failure that reached the owner, a Run that asks, and the quiet state; one
close-up of the rows and the chip. The frames say "retry"; the product says "recovering", after
Fractory's term.

## User stories

1. As the owner arriving in the morning, I want the Runs that need me at the top of the section,
   so that I see them without scrolling.
2. As the owner, I want one number in the header for everything waiting on me, so that I know
   whether to look at all.
3. As the owner, I want a key and a click that take me to the next thing waiting on me, so that
   triage is one keystroke per item.
4. As the owner, I want a running Run to say what it is doing and how far along it is, so that
   "running" is information.
5. As the owner, I want a failed row to say what it failed on and when, so that I choose between
   re-run and reading the log without opening anything.
6. As the owner, I want a Run the factory is recovering to stay out of the failed list, so that
   red means me.
7. As the owner, I want a question I already answered to stop asking, so that the count is true.
8. As the owner, I want a stopped Run whose Ticket is done to be finished, so that work closed
   elsewhere does not stay red.
9. As the owner, I want the header, the Overview and the metrics card to agree, so that I trust
   the number.
10. As the owner with one Project queued twenty deep, I want the queue folded to a line, so that
    it does not push everything else off the screen.
11. As the owner away from the manager, I want a banner when a Run needs me, so that I do not
    have to watch for it.
12. As the owner on a basic-glyph terminal, I want every stage told apart without colour.
13. As a mouse user, I want every heading, the chip and every row action reachable by click.
14. As the owner on an older Fractory, I want Runs without the new fields drawn as they are
    today under the right heading, so that nothing breaks before Fractory is rebuilt.

## Implementation decisions

- **Stage is a pure function** of a Ticket's latest Run, its answer sidecar, its solved mark and
  the Ticket Snapshot's status for it. It lives with the Run model, not in the rail.
- **The Run decoder gains** `activity`, `failure` and the `recovery` Trigger kind, each optional,
  with field names copied from Fractory's `src/contracts/run.ts`. Fixtures copy the schema too.
- **An attention item is a pure value** in a leaf package: kind, key, state, since. Each section
  maps its own rows onto it once, and the attention filter, the chip and the jump read that one
  list. The five copies of the filter rule go.
- **The jump key** is added to the key table in the store and to Settings like any other key;
  its default is the first free of `]`, `}`. The keys card and the footer name it.
- **Stage headings fold state** is kept the way group fold state is.
- **Banners** go through the existing notification path, keyed on a transition seen between two
  polls; the first poll after start raises nothing.
- **Computer usage's default fold** changes for a fresh store only; a stored choice wins.
- **Coverage.** Nothing here is per tool. Glyphs get their basic counterparts.

## Testing decisions

The seam is the rail drawn from Run records on disk: write records and sidecars in a temp
registry, build the model, read the frame. Prior art is the Runs rail and Overview tests.

- Each stage from a fixture record; an empty stage draws no heading.
- Recovery, answered and done-Ticket fixtures land under Running, nowhere and Finished.
- The three counts from one registry are equal.
- The jump visits every attention row in order across sections and wraps, with a section folded.
- A record with none of the new fields draws as before.
- A banner on a transition and none on the first poll.
- A capture of the built binary against a copy of a real registry before the pull request says
  it works.

## Open questions

- Whether the stage headings should also apply to the Overview's Ticket rows.

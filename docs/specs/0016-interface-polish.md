# Spec 0016: Interface polish

Status: accepted (2026-12-03). Vocabulary: [GLOSSARY.md](../../GLOSSARY.md).

## Goal

A review of the built manager against the owner's real factory on 2026-12-03 scored it 32 of
50 on the terminal review checklist. [Spec 0015](0015-runs-by-stage.md) takes the largest
finding, what needs the owner. This Spec takes the rest: twelve small, independent defects that
each cost a wrong keypress, a scroll or a second look. None of them is a feature. Together they
are the difference between a screen that works and one that reads.

## Non-goals

- **The footer legend and the detail column.** Both are being hill climbed and land by that
  route.
- **A form that creates a Bot Profile.** It needs its own Goal.
- **Deleting anything the owner archived.** Old archived Sessions fold; they are never removed.
- **Calling a forge.** A Pull Request's age comes from the Pull Request Snapshot.
- **Consolidating the design canvas.** `consolidate-design` does that after these ship.

## Solution

1. **Keys card opens where the cursor is.** `?` opens on the section for the row under the
   cursor, with the other sections below it, and a key steps between sections.
2. **One key, one verb, written down.** The keys card states the four verbs that hold on every
   row: `.` dealt with, `R` run again, `space` act on the row, `a` put away. `m` on a Run row
   opens the Project metrics card instead of the Move dialog, which a Run cannot use.
3. **Enter on a Run row selects it.** Opening the Run's log gets a key of its own, so the cursor
   never lands in a new terminal by surprise. Enter on the Runs header still opens the Overview.
4. **Solved says so.** Marking a Ticket solved raises a toast that names the Ticket, says where
   it went and offers the undo.
5. **Settings in groups.** The Settings card groups its rows under headings that fold, and a key
   steps between groups.
6. **Pull Requests.** A row carries its age. Enter on a Pull Request with a Run or Session on
   its branch moves the cursor to it. The row menu gains "hide all by this author", stored like
   a hidden Pull Request, and the Project line says how many are hidden and by whom.
7. **Narrow terminals.** Under 120 columns the rail keeps its titles and drops what a heading
   already says: the state word, then the Project. The header chip keeps its numbers.
8. **Overview rows.** A running row's elapsed time is labelled against the Project's usual Run
   time, and only when it is over. Only the selected running row shows its last log line.
   Queued rows fold as they do in the rail.
9. **Lists that grow.** The archived view folds Sessions archived more than 30 days ago under
   one line. A solved mark whose Run record is gone is removed.
10. **Bots.** The Bots section is not drawn while no Bot Profile exists.
11. **Usage near a limit.** A Login at 80% of a Usage Window joins the header chip, and at 100%
    it turns Errored. Each crossing raises one banner.
12. **Banners for the rest.** A Pull Request that newly fails or conflicts, an Automation whose
    last firing failed and an Agent Surface that newly asks raise the banner a waiting Session
    raises, under the same setting.

## Design

[interface-polish-v1](https://claude.ai/artifact/8DSHa7tSWzKCEyZ4pjSdxo#page-interface-polish-v1)
on the design canvas: seven full screens, one change each, for items 1, 3 to 8 and 10 to 11. They
are drawn on top of the runs-by-stage-v1 proposal.

## User stories

1. As the owner, I want `?` to show the keys for the row I am on, so that I do not scroll five
   pages for one key.
2. As the owner, I want the same key to mean the same verb on every row, so that my hands learn
   it once.
3. As the owner, I want Enter never to open a terminal I did not ask for.
4. As the owner, I want to undo a solved mark I pressed by mistake.
5. As the owner, I want to find a setting by its group.
6. As the owner, I want bot pull requests out of my list in one step, and to see they are hidden.
7. As the owner, I want to go from a failing Pull Request to the Run that is fixing it.
8. As the owner on a laptop screen, I want to read a row's title before its state word.
9. As the owner, I want a Run that is taking too long to say so, and one that is not to stay
   quiet.
10. As the owner after a year of use, I want the archived view and the registry not to fill with
    things I finished long ago.
11. As the owner who uses no Bots, I want no empty section.
12. As the owner, I want to know a Login is near its limit before a Session stops on it.
13. As the owner away from the manager, I want one banner rule for everything that needs me.

## Implementation decisions

- Every item reads the shared attention list of Spec 0015 where it counts or raises something;
  items 6, 11 and 12 map onto it rather than adding a rule.
- New keys (the Run log key, the section and group step keys) live in the key table in the store
  and in Settings. Defaults are chosen from keys free on that row.
- "Hide all by this author" is one more row in the hidden Pull Requests table, keyed by Project
  and author login, pruned when no Pull Request by that author remains in the snapshot.
- The Pull Request age needs an optional `updatedAt` on Fractory's Pull Request Snapshot,
  merged there first. Without the field the row draws no age.
- The usual Run time of a Project is the median the metrics card already computes.
- The 120-column rule is one function of width, tested at 100, 120 and 150 columns with a CJK
  and an emoji title.
- Nothing here is per tool.

## Testing decisions

Each item is tested at the seam its neighbours use: a frame built from fixture records for the
rail and the Overview, the card's own model for Settings and the keys card, the notification
path's transition test for banners. Each pull request carries a before and an after frame from
the built binary.

## Open questions

- Whether the archived view's 30 days should be a setting.

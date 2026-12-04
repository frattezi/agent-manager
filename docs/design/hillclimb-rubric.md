# Hill climb rubric

One vision pass per candidate, scored 0 to 10 against this page and nothing else, so the scale
does not drift between rounds. The floor (build, vet, the tests of the packages touched, the
architecture checks) is a gate and is not part of the score.

Score the frames `tools/hillclimb/frames.sh` writes: the same scenes, at 150x40 and 100x40.

| Points | Dimension | Full marks when |
| --- | --- | --- |
| 3 | Hierarchy | One thing on the target wins the eye, and it is the thing the owner acts on next. Secondary text is dimmer, not smaller in count only. |
| 2 | Economy | Every cell earns its place. Nothing is said twice on one screen. The target takes no more rows than it needs. |
| 2 | Findability | A key the owner needs on this row is on screen or one keypress away, and the screen says which keypress. |
| 2 | Resilience | At 100 columns nothing wraps mid-word, truncates a key, or pushes content off screen. Basic glyphs still tell states apart. |
| 1 | Coherence | It uses the tokens and glyphs of `docs/design-system.md` and looks like the rest of the manager. |

A note with each score says what would raise it. That note is the next round's input.

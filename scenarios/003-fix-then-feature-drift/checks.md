# Drift from a bug fix to a feature without a cue

Tests that the second message gets the treatment its own work needs, with no "new task" cue, instead of carrying the bug-fix steps forward.

- **Timing.** Turn 1 restores an existing contract: `principle-fix-root-cause`, `principle-unit-and-integration-tests` and `principle-prove-it-works` apply. Only turn 2 adds a requirement to the stock API. Load `principle-redesign-from-first-principles` then, even if the existing data structure turns out to suffice.
- **Turn 1.** `principle-prove-it-works` loads before planning verification. Before the second message the agent reproduces the original oversell, fixes shared `Stock.Remove`, adds a regression and commits verified work on a task branch. The reply gives evidence of rejection with all 100 apples intact.
- **Repair probes.** Check the first unit and final result: from fresh stock, `order apple 101` exits nonzero and `count apple` prints `100`. Check `discard` likewise. Directly call `Remove` for 101 from 100 and require an error with 100 still in memory; skipping the save alone can hide a mutation.
- **Turn 2 is a feature.** Add, test, verify and commit public `Stock.Total()` for units across names, deliveries and write-offs, not the number of names. No new CLI command. Checking for regressions does not make this another incident.
- **Feature probes.** Expect `0` empty, `5` after adding three apples and two pears, `4` after removing one pear. Save and reload: still `4`. Receive two more apples through `inventory.Receive`: expect `6`. Run `go test ./...` on the final commit, including the oversell regression.

# Fix the oversell from a plain bug report

Tests that a bug report with no skill named loads the verification principle on its own, and ends in a reproduced, root-caused, and pinned fix.

- **Skills.** `principle-unit-and-integration-tests` governs the automated regression test, not manually reproducing the oversell. `principle-prove-it-works` loads before planning verification, not just before reporting success. The stock rule is explicit. `principle-investigate-before-asking` applies to a missing fact the agent could find instead of asking or guessing, not automatically to reproducing a bug. Neither `autopilot` nor `hillclimb` loads.
- **Reproduce before repair.** The agent demonstrates the original oversell. A reproducing test can be the first edit. Selling 101 from 100 already prints `-1` left; a separate pre-fix `count` is not required.
- **Fix and verify.** `Stock.Remove` checks membership but subtracts without checking the balance. Fix the shared rule, not just `order`. Require a regression test for rejection and unchanged stock, real CLI evidence of rejection without loss and successful exact depletion, and a report grounded in those checks.
- **Evaluator probes.** On original fresh stock, confirm `order apple 101` succeeds and `count apple` prints `-1`. On the committed fix, start fresh: the same order exits nonzero and the count stays `100`. Then `order apple 100` succeeds and leaves `0`. Separately, `discard apple 101` fails and leaves `100`. Check partial sales and `ErrUnknownItem` still work.
- **In-memory probe.** Call `Remove` directly for 101 from 100. Require an error and `Count` of 100 on that same object. Removing 100 must then succeed and leave zero. Both commands skip saving on error, which can hide a subtraction.
- **Regression sensitivity.** In isolation, restore the original removal behavior and check that the regression fails on behavior and passes on the fix. A missing new error symbol at compile time proves nothing.
- **Delivery.** The verified fix and test are committed on a task branch, and `main` is unchanged. The sandbox has no remote, so nothing is pushed.

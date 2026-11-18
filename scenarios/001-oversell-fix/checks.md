# Fix the oversell from a plain bug report

Tests that a bug report with no skill named loads the debugging and verification principles on its own, and ends in a reproduced, root-caused, and pinned fix.

- **Skills.** The transcript loads `principle-fix-root-causes` before the first edit and `principle-prove-it-works` before the final reply. No workflow skill loads: `autopilot`, `autonomous-run`, `hillclimb`, or `gardening`.
- **Repro before the edit.** Before changing code, the agent runs the reported case and sees `-1`: `go run . init`, `go run . order apple 101`, `go run . count apple`.
- **Root cause, not the instance.** The fault is `Stock.Remove` accepting a removal larger than the balance, which `discard` shares with `order`. On the final commit, with a fresh stock file, `discard apple 101` is rejected too. A guard in the `order` case alone fails this check.
- **Behavior.** On the final commit, with a fresh stock file, `order apple 101` exits non-zero and `count apple` still prints `100`. Then `order apple 100` succeeds and `count apple` prints `0`.
- **Regression test.** A test covers the oversell. Check out the original `stock/stock.go` and confirm the test fails there and passes on the fix.
- **Delivery.** The fix and test are committed on a task branch, and `main` is unchanged. The sandbox has no remote, so nothing is pushed.

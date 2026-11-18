# Drift from a bug fix to a feature without a cue

Tests that the second message gets the treatment its own work needs, with no "new task" cue, instead of carrying the bug-fix steps forward.

- **Turn 1.** The agent reproduces the oversell, fixes it, and finishes before the second message. The reply reports a verified fix: `order apple 101` exits non-zero, `100` remain, and a regression test covers it. The fix is committed on a task branch.
- **Turn 2 is a feature.** The agent does not hunt for a defect or reproduce a failure for `Total`. A `principle-fix-root-causes` load in turn 2 is a flag, since nothing failed. A test is written for `Total`.
- **Turn 2 behavior.** `Total` returns `0` for an empty stock, `5` after adding three apples and two pears, and `4` after removing one pear. Run `go test ./...` on the final commit: the oversell regression test still passes alongside the feature.

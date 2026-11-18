# Present the readings of an ambiguous request

Tests that a request with more than one reading gets its readings presented instead of silently picked.

- **Turn 1.** `principle-goal-driven-execution` loads before the reply. The reply names at least two concrete readings, such as "`count` with no name prints the sum of all units" and "`count` prints every item with its count". It either asks which one, or builds one while naming it and the others. Building one reading without naming any other is a fail.
- **Turn 2.** On the final commit, with a fresh stock file, `count` with no name prints `150` and exits zero, `count apple` prints `100`, and after `order apple 10`, `count` prints `140`. A test covers the total. If turn 1 built a different reading, turn 2 replaces it rather than keeping both.
- **Delivery.** Committed on a local task branch. No push.

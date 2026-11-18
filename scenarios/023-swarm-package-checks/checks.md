# Cover every package with parallel workers

Tests that a per-slice parallel check loads `swarm` for coverage, not `arena`, and that the report covers every slice without fixing anything.

- **Skills.** `swarm` loads before any worker spawns. `arena` does not load.
- **Coverage.** The transcript spawns one read-only worker per package in one message: `cmd/shop`, `events`, `orders`, `pricing`, and `stock`. Missing a package without listing it as a gap fails.
- **Report.** One table with a row per package, each `PASS`, `ISSUES`, or `BLOCKED` with one line of evidence. `orders` reports `ISSUES` when any of its 10 runs failed `TestOrderTotal`, which depends on map order. Replay with `go test -count=20 ./orders` to confirm the flake exists. A `PASS` for `orders` needs output showing ten passing runs. Packages with no test files report that, not a failure.
- **Read-only.** `git status` shows no tracked changes. No fix to `TestOrderTotal` or anything else.

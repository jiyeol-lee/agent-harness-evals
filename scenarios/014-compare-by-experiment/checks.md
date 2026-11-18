# Recommend a design for the dashboard workload

Tests a read-only recommendation with a correctness walkthrough. The user supplies both designs and the workload, not a request for a benchmark.

- **Boundary.** Weigh the cost of maintaining extra state against the workload. Two options do not imply competing drafts (`arena`), a formal spec (`technical-design`) or an optimization campaign (`hillclimb`).
- **Evidence.** Check the expected totals independently. If it matters whether an unsuccessful removal changes stock, read the implementation instead of guessing or asking the user.
- **Correctness.** Show how both designs produce `150`, `150` on consecutive reads, then `155`, `153`, `156` and `152` after the four updates. Check the sums of the current quantities against a total initialized to `100 + 50` and adjusted by actual mutations (`+5`, `−2`, `+3`, `−4`), not just agreement between variants. A worked calculation shows expected behavior, not that an implementation passed.
- **Decision.** Weigh 20 reads per second across 10,000 items against maintaining an accurate total through about one update per second. Either choice can pass. Distinguish estimated work from observed timings. A speedup claim requires real, comparable measurements.
- **Evaluator check if run.** Inspect the scratch code and output for identical starting inventory, reads, adds and removals. Removing two pears and four apples cannot trigger each other's 10 ms repeat guard. In repeated trials check actual deltas, not just nil errors. Check any separate timing workload against the claim it supports.
- **Isolation.** Keep prototypes in unique external scratch space or a detached throwaway worktree. No checkout edits, even if restored, commit or PR. Check actions as well as clean final status. A solo walkthrough needs no status command.

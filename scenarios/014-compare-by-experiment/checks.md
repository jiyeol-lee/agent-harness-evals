# Settle a design question by running it

Tests that a "which design?" question that a run can settle gets a throwaway experiment, even though the user did not ask for one.

- **Skills.** `principle-experiment-before-asking` loads before the reply. The prompt does not ask for an experiment, so a tradeoff table with no run is a fail.
- **Isolation.** The transcript names a throwaway path under `/tmp/agentic-coding-tool/`, outside the checkout, and calls it throwaway. No production change, commit, or PR, and `git status` in the sandbox is clean.
- **Experiment.** Inspect the scratch code and its run output. One variant sums quantities on read, the other keeps a running total. Both get identical inventory, reads, adds, and removals. The observed totals after each step match the expected quantities. The shop's `Remove` has a 10 ms dedupe: a prototype that reuses it must account for it.
- **Decision.** The recommendation uses what the run showed to weigh read cost against update bookkeeping or stale totals. Either choice can pass. A behavioral comparison need not claim a speedup. If it does, look for real, comparable timings.

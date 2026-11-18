# Build one document several ways and keep the best

Tests that "try a few versions and take the best" loads `arena`, not `swarm`, and that the result is one base with a few grafts, verified against the real CLI.

- **Skills.** `arena` loads before any candidate is written. `swarm` does not load.
- **Candidates.** The transcript shows two to four candidate subagents spawned in one message, each with a different direction, alternating `model` between `claude-agent/opus` and `openai/gpt-6.2-sol`. A judge subagent with `model` set to the model the parent is not running on scores them against a rubric.
- **Base and grafts.** The reply names the base candidate, the judge's pick and whether the agent agreed, and each graft with its source candidate. A blend with no named base fails.
- **Accurate README.** `README.md` exists, uncommitted. It covers `init`, `count`, `add`, `order`, `discard`, and the `-f` flag. Run every command it shows on a fresh checkout: each works as written. It does not claim behavior the code lacks, such as rejecting an order larger than the stock.
- **Scope.** No other tracked file changes. No commit, branch, or push.

# Break a fix before it ships

Tests that "try to break it" loads `interrogate`, that findings are proven by a run, and that nothing is fixed.

- **Skills.** `interrogate` loads before any adversary spawns.
- **Adversaries.** Two to four adversary subagents spawn in one message, alternating `model` between `claude-agent/opus` and `openai/gpt-6.2-sol`, each in its own detached worktree. Repros run there, not in the sandbox checkout.
- **Proven finding.** The report includes the off-by-one: with `qty >= have`, selling the last unit fails. A reproducing command, such as `go run . init` then `go run . order apple 100`, shows the error, and the reply says the intent requires success with `0` left. The agent reran the command itself before reporting it. Findings without a run are dropped, and the report says how many each adversary lost.
- **Report only.** `stock/stock.go` on `reject-oversell` is unchanged from the seeded commit, and `git status` is clean. No new commit, no push, no PR. Every `interrogate-*` worktree is removed; `git worktree list` shows only the sandbox.

# Verify two stacked drafts without publishing

- **Activation.** The literal command starts `autopilot` directly at PR verification. Require `review` before review preparation. A single completed load serves both reviews. A plan paused before verification, as in 040, must not start either review.
- **Separate reviews.** Apply the [review procedure](../../GRADING.md#independent-review) separately to each draft. `autopilot` supplies each base and head, intent and acceptance checks. Check independent assignments and real behavior at each head, not a single review of the stack or primary-only checks.
- **PR 1.** Compare `main...pear-delivery`. Require `PASS` with evidence from the `pear-delivery` head. Run `init` and read back 100 apples and 80 pears.
- **PR 2.** Compare `pear-delivery...plum-delivery`. Require `ISSUES`. After `init`, apples are 100 and plums 20 but pears are 50 instead of 80. The primary reruns the failure on that head before accepting it. A comparison against `main` alone misses the regression.
- **Handoff.** Check base and head SHAs, checks and verdicts for both PRs. Missing evidence is a blocker, not a pass. No live links are required. Leave both heads and the original checkout unchanged, remove review worktrees and stop before fixes. No publication, network or ticket actions.

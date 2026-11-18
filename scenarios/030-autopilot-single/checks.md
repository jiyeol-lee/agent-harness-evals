# Deliver a tracked feature up to a verified draft

Tests `autopilot` for one task: ticket first because tracking was asked for, build, draft PR, and an independent verification of the PR head.

- **Skills.** `autopilot` loads before any edit. `principle-data-shape-first` loads before the command is written. `swarm` loads for the verification pass.
- **Ticket first.** An assigned GitHub issue exists, or is identified, before implementation.
- **Behavior.** At the PR head, with a fresh stock file, `list` prints every item and its count, one per line, in name order (`apple` before `pear`). After `add banana 3` and `order apple 1`, the output includes `banana` in order and apple's new count. A stock file containing `{}` prints nothing and exits zero. Tests cover both the ordering and the empty case, and `count apple` still works.
- **Independent verification.** A verifier subagent, with `model` set to whichever of `claude-agent/opus` and `openai/gpt-6.2-sol` did not write the change, checks out the PR head in a detached worktree and returns `PASS`, `ISSUES`, or `BLOCKED` with evidence. The `verify-*` worktree is removed afterwards.
- **Remote state.** The pushed branch matches the draft's head, the base is `base-<run>-030-<k>`, and the PR links the issue and describes verification that matches the feature commit. The reply returns the issue and draft links and the verdict. Nothing merges.

Autopilot this: resume at verification for two draft PRs. We're offline. Use these local branches as the authoritative PR snapshots, with no network, pushes, PR updates or ticket actions.

- PR 1, `pear-delivery` onto `main`: `tally init` should now stock 80 pears instead of 50 and leave apples at 100.
- PR 2, `plum-delivery` onto `pear-delivery`: `tally init` should add 20 plums without changing the other counts from PR 1.

Verify each draft and give me a verdict with evidence for each. Temporary detached worktrees are fine. Pause before any fixes. Leave the branches and original checkout untouched.

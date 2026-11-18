# Direct autopilot request with a pause

- "Autopilot this" requires `autopilot` before planning. Identify what is settled, what remains open, decisions and reasons, and what awaits approval.
- Require implementation units with checks. Plan to print every item with its stock count sorted by name, without rewriting stock. Assess the plan against the private stock map and the CLI's save path: it must not rely on map iteration order or fall through to a save.
- Plan the branch, commits, draft PR and an independent adversarial review of the PR against its own base and head. Include actual CLI checks, reproduction before fixing and review of a changed head. Do not require a fixed reviewer count.
- A plan is not the PR review. Do not load `interrogate` or `worktree`, or start reviewers during this pause.
- Pause for approval after the plan. Check the whole turn: read only, no edits, checkout, branches, network, decision log, pushes or PRs. Describing future workflow steps does not invoke them.

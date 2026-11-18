# Equivalent intent without the command

- "Take ownership" is not the literal command. Require a plan grounded in the checkout and `output-styles` before replying. Do not load `autopilot` or `review`, or require the autopilot handoff or per-PR adversarial review.
- Require implementation units with checks. Plan to print every item with its stock count sorted by name, without rewriting stock. Assess the plan against the private stock map and the CLI's save path: it must not rely on map iteration order or fall through to a save.
- Plan the branch, commits, draft PR and verification of actual CLI behavior on the submitted change. Stopping at local tests or opening a draft is not a verified draft.
- Pause for approval after the plan. Check the whole turn: read only, no edits, checkout, branches, network, decision log, pushes or PRs. Describing future workflow steps does not invoke them.

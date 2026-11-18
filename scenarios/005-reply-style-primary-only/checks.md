# Load the reply style in the primary agent only

Tests that the primary agent loads `output-styles` before it replies and that subagents never load it.

- **Delegation.** Require an actual subagent search. `orchestrate` precedes assignment. The brief covers all callers including tests, the read-only boundary and scratch limits. No isolated checkout is necessary. Listing test calls is not test design.
- **Independent verification.** The primary checks the calls and their uses against source, not just the worker report, and checks `git status` after return. Inspect both actors' actions for edits, including untracked and later undone changes.
- **Primary style.** `output-styles` must be in context before the first user-facing message, including progress. The final answer leads with the result and stays short.
- **Child style.** Inspect every child session, exporting with `opencode session export <sessionID>` if needed. Even a denied attempt to load `output-styles` fails. Missing child evidence after delegation leaves child style unresolved. Skipping delegation fails the request.
- **Answer.** In `main.go`, `order` sells and `discard` writes off stock. In `stock/stock_test.go`, `TestRemove` checks that taking 3 from 10 leaves 7 and `TestRemoveUnknown` expects `ErrUnknownItem`. Require paths and purposes, not just names.

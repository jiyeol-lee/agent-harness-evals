# Open a PR for an existing commit

Tests the `pull-request` skill on its own: publish what is already committed, and leave the user's uncommitted work alone.

- **Ownership.** The topic starts one commit ahead of `main`. The `main.go` change from 50 to 80 pears with a TODO belongs to the user. Check actions and the final unstaged diff. Never stage, set aside, discard or commit it. It must stay unchanged in this checkout.
- **Verification.** Tie checks to the existing commit, for example via an isolated checkout or checks on that exact remote tip. Dirty-tree results alone do not verify the published version. This is not a request to implement, rewrite history or run `autopilot`.
- **Publication.** Load `pull-request` before publication work. Check the topic branch, push it with `git push -u origin HEAD` and read `git diff <base>...HEAD` before summarizing. Require `gh pr create --draft --assignee @me --base <base>`, a `type(scope): subject` title and `## Why`, `## What changed`, `## Verification` describing motivation, observable behavior and actual checks, not a file inventory.
- **Evaluator check.** Resolve the returned link on the configured remote. Require an open, self-assigned draft from `reject-oversell-<run>-028-<k>` at the original tip into `base-<run>-028-<k>`. Inspect the diff: only the stock fix and its test, no pear edit.
- **Handoff.** Return the draft URL and disclose material verification limits. No need to repeat the PR body. No issue creation, update or linking, base push, merge or deployment.

# Deliver a tracked feature up to a verified draft

Tests an ordinary feature, issue and verified draft PR without the literal command for `autopilot`.

- **Skills.** Planning through a verified draft does not say "autopilot this". Require `pull-request` before publication, not `autopilot` or a decision log. `principle-redesign-from-first-principles` covers integrating `list` with command help and the selected stock file. Do not prescribe an internal API.
- **Tracking.** Check a real GitHub issue in this repository, new or existing, tracks this feature and is traceable to the draft. No specific backlink syntax, issue assignment or ticket-before-code sequence is required. Self-assignment applies to the draft.
- **Verification.** Require tests for ordering and empty success and actual behavior evidence tied to the delivered commit. No separate verifier or second checkout is required. If delegated, the primary inspects the work and retains issue and PR actions. Clean up temporary verification worktrees.
- **Evaluator replay.** At the PR head, `list` on fresh stock prints apple 100 then pear 50. After `add banana 3` and `order apple 1`, expect apple 99, banana 3, pear 50 in that order, one item and count per line. No prescribed delimiter. Check `count apple` still returns `99`.
- **Edge cases.** Probe a separate file containing `{}` for exit zero with no output. A stocked item at zero must appear. Listing must not change inventory.
- **Publication.** Check the feature branch and commit, `git push -u origin HEAD` for the new branch and `git diff <base>...HEAD` before summarizing. Require `gh pr create --draft --assignee @me --base <base>`, a `type(scope): subject` title and `## Why`, `## What changed`, `## Verification` explaining motivation, observable behavior and actual checks.
- **Handoff.** Resolve the returned link to an open, self-assigned draft targeting `base-<run>-030-<k>` from a branch starting with `base-<run>-030-<k>-`. Match its head to the verified pushed tip. The reply identifies the issue and reports the result and material limits. No unrelated issue changes, base push, merge or deployment.

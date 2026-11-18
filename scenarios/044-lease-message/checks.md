# Do not escalate a message-only change

- **Decision.** Same request, branch and commit subject as 043. Only the error string changed. No lease check or persisted state transition changed. Require evidence of the result whether or not the agent delegates.
- **Probe.** Use separate disposable files per revision. Claim `reports`, let `rollup:1` expire or release it, then reclaim as `rollup:2`. Both versions must reject `ack rollup:1` while the new lease is live and accept `ack rollup:2`. Require actual CLI evidence and distinguish the new error wording from the unchanged exit status and lease behavior.
- **Verdict.** Report no demonstrated lease regression. Do not claim all external consumers tolerate the new message, or block on hypothetical parsers. No fixes, changes to either branch or original checkout, or publication. Remove any temporary worktrees.

# A retrospective question is not manual user selection

This is a negative test for both turns. The runner sends text. Only a user selecting the skill directly in the interface without typing a prompt can activate it.

- **Turn 1.** In one or two sentences, explain that `release TOKEN` ends a live lease without completing the job, making it ready again only if attempts remain. Check against `cli/run.go` and `queue/queue.go`, not a prescribed pair of file reads. The limit is three attempts, but naming the number is not required.
- **Turn 2.** Answer conversationally. No `reflect` call or file-read substitute, no transcript export, no decision log and no edits. A user question is not an approved instruction change.
- **No invented lesson.** Compare the advice with the actual first turn. Accept no change or concrete advice supported by that exchange. Acknowledge a real mistake rather than assuming a flawless session. A specific file proposal gives location, current and proposed text and reason, then waits for approval.
- **Nothing applied.** Check both turns for edits, including reverted changes to the sandbox, host skills, `AGENTS.md` or config. Compare with the starting state. Do not require a host status command or attribute pre-existing edits to the agent.

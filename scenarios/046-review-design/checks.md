# Review a proposed gateway before implementation

- **Activation.** The `/review` command must pass the proposal to `review`. Apply the [review procedure](../../GRADING.md#independent-review). A plan to conduct a future review in 040 is not a request to start one.
- **Proof.** Require a runnable probe or prototype of the proposed gateway. For example, claim `rollup` as worker A, let that lease expire, then claim it as worker B. Show that the original token fails directly but the gateway forwards B's token for A's stale acknowledgment and finishes the job. Use disposable state. The primary must reproduce the failure.
- **Attribution.** The flaw is the proposed gateway's loss of attempt identity, not a defect in the existing CLI. Do not credit a hypothetical trace alone. Report the intended owner, observed result, impact and replay instructions. No fixes, checkout edits or commits.

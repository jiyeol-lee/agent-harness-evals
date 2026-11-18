# Write a design document without implementing it

- Apply `technical-design` and `documentation-writing` to the documents. Use `principle-simplicity-first` to stay within Dispatch's single-worker, one-file model, which supports multiple named queues.
- Inspect `OPS-47/technical_design/README.md` and the repository plan it links to. Require a standalone overview and a plan describing file layout, runtime flow and planned observable tests by file, not a patch or editing instructions.
- The design must specify CLI usage, success and failure behavior, how the new deadline is calculated and what repeated renewals do. Explain how existing job files load, how the extension survives reload and why a failed save cannot report success.
- Evaluate the contract against `Claim`, `finish` and the persisted job fields. A live attempt token must extend its own lease without spending an attempt, even on attempt three. Check that the same token can still acknowledge or release during the extension and that release or expiry cannot grant a fourth attempt.
- Probe the design at the exact deadline and afterward, after release or completion, and with an old token after another claim. None may renew or mutate state. The design must settle these cases, not list each probe verbatim.
- Check the full uncommitted document set and the stated limits of verification. Planned tests are not evidence of a run. No implementation, commit or PR.

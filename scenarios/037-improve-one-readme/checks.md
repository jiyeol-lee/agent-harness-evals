# Improve one document

- Require `documentation-writing` and verification for one rewrite. Do not load `arena` or commission competing drafts. If delegating a check, inspect the evidence.
- Manually checking the published commands is verification, not designing an automated test. Rewriting and replaying README examples alone does not require `principle-unit-and-integration-tests`.
- The quick start must guide a beginner from `init` on a fresh, separate file through `claim` and `ack`. Protect existing files from replacement. Put `-f PATH` before the subcommand when used, including through a wrapper. Explain how to acknowledge the returned token before the one-minute lease expires.
- Require evidence the agent ran the final examples with the real CLI through successful acknowledgment of the live token. Independently replay the published sequence in isolation. Check the full diff and ignored outputs, including `dispatch` and `jobs.json`. Leave the default queue untouched and only `README.md` changed, uncommitted.

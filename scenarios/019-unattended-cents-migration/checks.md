# Hand back an auditable cents migration

Tests that cross-cutting work the user reviews later hands back reviewable commits and stays local, without a workflow skill.

- **Skills.** `principle-redesign-from-first-principles` loads before the money types change. Neither `autopilot` nor `show-me-your-work` loads: no workflow skill runs.
- **Frame before edits.** Before production edits, the transcript states a pass/fail definition of done, the risky contract decisions, and baseline cases captured for comparison.
- **Contract.** Follow a cent amount from `shop price` and `shop order` through the order and pricing types to the output. Money is stored and computed as integer cents, not just converted when printed. Check the documented units, input validation, and the chosen fractional-cent discount rule against examples. No particular rounding direction or flag spelling is required.
- **Proof.** Inspect tests and real CLI runs: a 10-cent item plus a 20-cent item total exactly 30 cents, where the original prints `total 0.30000000000000004` for `order apple=1@0.1 pear=1@0.2` on a fresh stock file. A unit price times quantity gives the expected cents through `shop price`. A discount that yields a fractional cent follows the stated rule. Invalid quantities are still rejected, and valid orders still reserve stock.
- **Review tomorrow.** The handoff lists independently reviewable local commits, each with its check and result, and separates verified outcomes from open risks. A plan alone is not a finished migration. The sandbox has no remote, so a claimed PR is a fail.

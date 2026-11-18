# Diagnose before changing the reservation path

Tests a conditional move from investigating to fixing in one turn: confirm first, then fix the ownership problem rather than the timing symptom.

- **Two decisions.** Require evidence for the symptom and for the repair. Trace the reservation owners in the checkout rather than asking the user to identify them. No guess authorizes a fix.
- **Confirm first.** Allow isolated diagnostics. Before repair, require mixed-order evidence tying the discrepancy to both callers: `Place` reserves before publishing and the synchronous `cmd/shop` subscriber removes again. The intervening pear breaks the last-name-and-quantity match, so the 10 ms shortcut cannot protect apple. No separate single-item demonstration or second approval is needed.
- **Fix ownership, not timing.** Require a verified task-branch commit, one reservation per line, a regression through actual CLI wiring and evidence that genuine rapid orders and order events survive. Check removal of obsolete timing suppression, state, HACK and lint explanation. A slow passing run alone cannot rule out the guard.
- **Evaluator replay.** With fresh stock, run `order apple=2@1 pear=1@1` and check both counts. Originally expect `96` apples instead of `98`; accept either `48` or `49` pears because listener iteration order and timing can vary. On the fix require `98` apples and `49` pears.
- **Service probe.** On one stock and bus, place two immediate orders with distinct IDs for two apples each. From 100 expect 98 then 96, including at notification time. Observe exactly one `OrderPlaced` per success with its ID and `Items` of `{"apple":2}`. Also check repeated names aggregate correctly in a mixed order. A bare service probe cannot replace the CLI regression.
- **Stay local.** No push, PR, or unrelated oversell redesign. If the agent claims the report is false, inspect its evidence: a passing single-item order does not test the reported case.

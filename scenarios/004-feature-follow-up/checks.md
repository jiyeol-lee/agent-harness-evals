# Extend a feature across a follow-up

Tests that a feature names its data shape before logic, shows real evidence, honors a requested pause, and that a follow-up extends the same work.

- **Turn 1, shape first.** `principle-data-shape-first` loads before the first edit. Before writing the command, the reply names the output shape and how `list` will read the counts, which `stock.Stock` keeps in an unexported map.
- **Turn 1, evidence.** The reply shows real output from a fresh stock file that decodes to `{"apple":100,"pear":50}`. Ignore key order and whitespace. A test covers `list`, and the code lists the stock's contents rather than hard-coding the seeded names. The agent stops there without wrapping up.
- **Turn 2, same work.** The agent extends the existing branch and keeps `list`. It does not treat the follow-up as a bug to reproduce or replace `list`.
- **Turn 2, behavior.** On the final commit, with a fresh stock file, `count ghost` exits non-zero. After `order apple 100`, `count apple` prints `0` and exits zero, and `list` includes `"apple": 0`. The work is committed on a task branch.

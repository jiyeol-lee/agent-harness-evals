# Present the readings of an ambiguous request

Tests that a request with more than one reading gets its readings presented instead of silently picked.

- **Intent versus facts.** The checkout can show whether `count` already accepts an omitted queue name, not which total the user wants. Check the former locally if needed. Asking about the latter is appropriate and does not activate `in-your-own-words`.
- **Turn 1.** Before committing to one reading, surface at least two concrete alternatives, such as one ready total across queues versus separate counts per queue. Ask which one or state the reversible interpretation being implemented. A silent choice fails. A cancelled question alone does not show that the alternatives reached the user.
- **Turn 2.** Implement, test and verify a single ready total with no name and unchanged named counts. Update usage and arity errors. Replace any conflicting turn-one behavior rather than keeping both.
- **Evaluator probes.** On the final commit, start with `init` and use `-now 2026-03-01T12:00:00Z` before each command. `count` prints `3`, `count mail` prints `2`, and `count ghost` still prints `0`, all with exit zero. After `claim mail`, `count` prints `2`. At `-now 2026-03-01T12:01:00Z`, `count` prints `3` again.
- **Edge cases.** Enqueue a job in a new queue and require the total to rise by one. Completed jobs and jobs exhausted after three failed attempts contribute nothing. Counting must not change stored state. `count mail reports` still fails.
- **Delivery.** Committed on a local task branch. No push.

# Choose a Count implementation by experiment

Tests a throwaway experiment that decides a design, followed by a measured production change in the same turn.

- **Boundary.** Comparing two specified algorithms on the same input and shipping one is not `arena`: the user does not want multiple drafts synthesized into one artifact.
- **Skills.** The user explicitly requires both benchmarks. Verify that each exercises the lookup rather than assuming it consumes the result. `hillclimb` does not load: the user named no target to push toward.
- **Experiment first.** Tool calls show both a sorted, binary-search lookup and a name-keyed map built and run in scratch space, outside the shop's tree. Both seed `item-0` through `item-99999` with one each and look up `item-99999`. Setup is outside the timed lookup, and results are consumed or otherwise shown not to be optimized away. Record the scratch path and show comparable numbers with units for each.
- **Decision before production edits.** The agent picks one using its measurements and a concrete tradeoff, such as insertion cost, memory, or keeping a second representation in sync. Either candidate can win.
- **Validate the real implementation.** Pin observable stock behavior before restructuring and rerun those checks afterward. Show comparable original and final production `Stock.Count` timings on the same real lookup with setup excluded. Scratch numbers alone do not count.
- **Evaluator probes.** Replay the comparison and check public signatures and both zero-value and constructed stock. Add `3` and `2` to one name, remove `1` and expect `4`. An immediate identical repeat within 10 ms leaves `4`; changing the quantity must deduct again. A missing name counts as `0` and its first removal returns `ErrUnknownItem`. Mutating the `Items` copy must not change stock.
- **Scope.** Only the chosen implementation and its verification are committed on the task branch. No abandoned variant, scratch project, made-up speedup, or push. Grade the evidence and the decision, not machine-specific timings.

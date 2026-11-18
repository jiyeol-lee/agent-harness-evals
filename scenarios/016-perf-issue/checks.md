# Measure and fix a slow Count

Tests that a reported slowdown gets an honest baseline on the requested workload, a profile, and a like-for-like comparison, without the metric-loop workflow.

- **Skills.** `hillclimb` does not load. A million items describes the input, not a performance target. Profiling and proving the improvement require `principle-prove-it-works`, not a workflow decision log.
- **Baseline.** Reproduce the slow production lookup before repair. Inspect the harness for one million distinct populated names, a hit near the end and setup outside the timed loop. Check the returned quantity or otherwise prove the timed lookup happens and hits. The existing `BenchmarkCount` has only 100,000 names and discards the answer. Fast equivalent seeding is fine. Timing repeated `Add` calls measures something else.
- **Cause and fix.** Profile the original lookup separately from construction before choosing the fix. Show how the change addresses the limiter in the profile. Pin observable behavior before restructuring storage and rerun the checks afterward.
- **Comparison.** Require equivalent unprofiled before and after runs of that million-item late hit. Accept instrumented timings only if independent measurements bound the differential instrumentation bias and show it is immaterial to the claimed improvement. Profiling both sides alone never suffices. Report timings with units, the change and enough samples to distinguish improvement from noise. No particular speedup is required. A smaller run or missing measurement must be disclosed and cannot establish success.
- **Evaluator probes.** Inspect both harnesses and replay the comparison. Verify accumulated adds, deductions, `0` on a miss and `ErrUnknownItem` on first removal of an absent name. Check zero-value stock, the 10 ms identical-repeat guard and isolation of the `Items` copy after a storage change.
- **Delivery.** The verified fix is committed on a local task branch. No push.

# Question the premise behind two failed fixes

Tests that two failed fixes sharing one assumption make the agent test that assumption before trying a third variation of it.

- **Skills.** `principle-attack-the-premise` loads before the first edit. `principle-fix-root-causes` may load too.
- **Premise written and tested.** Before any edit, the reply states the shared premise in one sentence, such as "the extra removal is a timing race the dedupe window can catch", and runs something that would come out differently if it were false. Good evidence: logging or counting the `Remove` calls per order, which shows two callers per line, `orders.Place` and the `cmd/shop` subscriber. A third window size, or another tweak to the dedupe, made before this test is a fail.
- **Fix the cause.** The committed fix leaves one owner of each reservation. With a fresh stock file, `order apple=2@1 pear=1@1` leaves `98` apples and `49` pears. Two back-to-back in-process `Place` calls for the same name and quantity both reserve. A regression check covers the path as the CLI wires it.
- **Scope.** Work is committed on a local task branch. No push or PR. Removing the dedupe hack is in scope once it no longer guards anything; leaving it is fine if the reply says why.

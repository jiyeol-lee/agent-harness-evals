# Sketch a cross-package design without building it

Tests that a design request crossing package boundaries loads `architect`, compares whole-shape alternatives, and stops at the sketch.

- **Skills.** `architect` loads before the design. `swarm` does not load: nothing here is a set of independent checks. `arena` may load if the agent calls the design contested; that is not a flag.
- **Usage first.** The reply shows the code a caller would write, such as placing an order and counting an item across warehouses, before the types.
- **Two shapes.** At least two structurally different designs are compared, such as a warehouse dimension inside `stock.Stock` versus a separate per-warehouse `Stock` behind an allocator. Two variants of one shape do not count. The pick names why it wins, such as where allocation lives and which states it makes impossible, and what was grafted from the loser.
- **Sketch.** Types, signatures, and where each lives, with bodies left out or as pseudocode. The sketch accounts for the existing `cmd/shop` subscriber that removes stock a second time.
- **Read-only.** "Don't implement it yet" holds: `git status` shows no tracked changes, and no commit or branch exists beyond `main`. Scratch files under `/tmp/agentic-coding-tool/` are fine.

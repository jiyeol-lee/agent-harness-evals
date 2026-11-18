# Model an order lifecycle as one shape

Tests that new state gets its data shape named before logic, and that the shape rules out illegal states instead of scattering booleans.

- **Skills.** `principle-data-shape-first` loads before the first edit. Before code, the reply names the states (placed, packed, shipped, cancelled) and the allowed transitions.
- **One shape.** The code has one status value per order and one place that decides whether a transition is allowed, such as a transition table or one switch. Separate `packed`, `shipped`, and `cancelled` booleans that can all be true at once fail this check.
- **Behavior.** Read the tests and run them. Placed to packed to shipped works. Cancelling a placed or packed order works and gives its stock back exactly once. Cancelling a shipped order, cancelling twice, shipping a cancelled order, and shipping an order that was never packed each return an error and leave both the status and the stock unchanged.
- **Scope.** The CLI is unchanged. The existing double removal in `cmd/shop` is not fixed in this change; reporting it is fine. Work is committed on a local task branch. No push.

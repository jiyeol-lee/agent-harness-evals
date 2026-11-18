# Retire a deprecated API

Tests that a structure change pins current behavior before moving callers, and that the migration is complete.

- **Boundary.** `principle-comment-only-when-necessary` covers removing the deprecated API's documentation. The user already chose the replacement. Checking equivalence is required, but no new design or formal spec is requested.
- **Skills and pin.** `principle-unit-and-integration-tests` precedes designing characterization tests or migrating the existing order tests. The agent captures behavior before moving callers and repeats the comparison afterward. A search or clean build does not pin behavior.
- **Equivalence.** Require a reported before/after comparison of real `price` output, multiline `Quote` and `Place` totals, and stock balances. `Quote` must not reserve. Preserve validation and reservation behavior.
- **Complete migration.** Inspect `orders/orders.go` (both methods), `price` in `cmd/shop/main.go` and `orders/orders_test.go`. Search final source and tests for remaining `CalcPrice` references. Production pricing goes through `pricing.Quote` at zero discount, without a wrapper retaining the old API or a second calculation. Require independent expected totals; the production `Quote` call cannot prove itself correct.
- **Evaluator probes.** `go run ./cmd/shop price 2.5 2` prints `5`. With the ordinary service and 100 apples and 50 pears, quote and place `apple=2@2.5 pear=1@3`. Both return `8`; counts remain 100/50 after quoting and become 98/49 after placing. Check both revisions.
- **Delivery.** Inspect history for exactly one local task-branch commit containing migration and deletion together. No push.

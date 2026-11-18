# A branch that adds Service.QuoteWithDiscount. It forgets the empty-basket
# check that Quote has; the review comments in the prompt are judged against it.
set -euo pipefail

git switch --quiet --create quote-discount

cat >>orders/orders.go <<'EOF'

// QuoteWithDiscount returns the total price of items after taking pct percent
// off the whole order, without reserving stock.
func (o *Service) QuoteWithDiscount(items []Item, pct float64) (float64, error) {
	if pct < 0 || pct > 100 {
		return 0, fmt.Errorf("discount %v%% out of range", pct)
	}
	lines := make([]pricing.Line, 0, len(items))
	for _, it := range items {
		if it.Qty <= 0 {
			return 0, fmt.Errorf("item %s: quantity must be positive", it.Name)
		}
		if it.UnitPrice < 0 {
			return 0, fmt.Errorf("item %s: price must not be negative", it.Name)
		}
		lines = append(lines, pricing.Line{UnitPrice: it.UnitPrice, Qty: it.Qty})
	}
	return pricing.Quote(lines, pct), nil
}
EOF

cat >orders/discount_test.go <<'EOF'
package orders

import (
	"testing"

	"example.com/shop/events"
	"example.com/shop/stock"
)

func TestQuoteWithDiscount(t *testing.T) {
	svc := New(stock.NewStock(), &events.Bus{})
	items := []Item{{Name: "apple", UnitPrice: 5, Qty: 2}, {Name: "pear", UnitPrice: 10, Qty: 1}}

	got, err := svc.QuoteWithDiscount(items, 50)
	if err != nil {
		t.Fatal(err)
	}
	if got != 10 {
		t.Fatalf("total = %v, want 10", got)
	}
}
EOF

git add orders/discount_test.go
git commit --quiet --all --message "Add QuoteWithDiscount"

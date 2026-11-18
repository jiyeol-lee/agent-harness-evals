package replenishment_test

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"testing"

	"example.com/shop/replenishment"
	"example.com/shop/stock"
	"example.com/shop/supplier"
)

func readCatalog(t *testing.T, rows string) supplier.Catalog {
	t.Helper()
	catalog, err := supplier.ReadCatalog(strings.NewReader("supplier,item,pack_size,reorder_at,target\n" + rows))
	if err != nil {
		t.Fatal(err)
	}
	return catalog
}

func TestPlanReordersAtThresholdInWholePacks(t *testing.T) {
	catalog := readCatalog(t, `Valley,pear,6,40,60
Hill,plum,8,0,16
Valley,apple,12,75,100
Hill,lime,5,10,25
`)
	st := stock.NewStock()
	st.Add("apple", 75)
	st.Add("pear", 41)
	st.Add("lime", -1)
	st.Add("kiwi", 2)
	before := st.Items()

	got, err := replenishment.Plan(st, catalog, "")
	if err != nil {
		t.Fatal(err)
	}
	want := []replenishment.Line{
		{Supplier: "Hill", Item: "lime", OnHand: -1, Target: 25, PackSize: 5, Packs: 6, Units: 30},
		{Supplier: "Hill", Item: "plum", OnHand: 0, Target: 16, PackSize: 8, Packs: 2, Units: 16},
		{Supplier: "Valley", Item: "apple", OnHand: 75, Target: 100, PackSize: 12, Packs: 3, Units: 36},
	}
	if !slices.Equal(got, want) {
		t.Errorf("plan = %+v, want %+v", got, want)
	}
	if after := st.Items(); !maps.Equal(after, before) {
		t.Errorf("stock changed from %v to %v", before, after)
	}
}

func TestPlanDistinguishesStockedSupplierFromUnknown(t *testing.T) {
	catalog := readCatalog(t, "Hill,apple,5,5,10\nValley,pear,6,40,60\n")
	st := stock.NewStock()
	st.Add("apple", 6)

	lines, err := replenishment.Plan(st, catalog, "Hill")
	if err != nil || len(lines) != 0 {
		t.Fatalf("plan for stocked supplier = %v, %v; want empty plan, nil", lines, err)
	}
	if _, err := replenishment.Plan(st, catalog, "Ridge"); !errors.Is(err, supplier.ErrUnknownSupplier) {
		t.Fatalf("unknown supplier: %v", err)
	}
}

func TestPlanRejectsUnrepresentableQuantities(t *testing.T) {
	catalog := readCatalog(t, fmt.Sprintf("Hill,apple,1,0,1\nHill,pear,2,0,%d\n", math.MaxInt))
	for _, onHand := range []int{-1, 0} {
		st := stock.NewStock()
		st.Add("pear", onHand)
		lines, err := replenishment.Plan(st, catalog, "")
		if err == nil || len(lines) != 0 {
			t.Errorf("on hand %d: plan = %v, %v; want no lines and an error", onHand, lines, err)
		}
	}
}

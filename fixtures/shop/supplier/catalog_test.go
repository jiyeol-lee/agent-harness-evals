package supplier_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"example.com/shop/supplier"
)

const header = "supplier,item,pack_size,reorder_at,target\n"

func TestCatalogBySupplier(t *testing.T) {
	catalog, err := supplier.ReadCatalog(strings.NewReader(header +
		"Valley,pear,6,40,60\n" +
		"\"Hill, Inc.\",plum,8,0,16\n" +
		"Valley,apple,12,75,100\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []supplier.Product{
		{Supplier: "Hill, Inc.", Item: "plum", PackSize: 8, ReorderAt: 0, Target: 16},
		{Supplier: "Valley", Item: "apple", PackSize: 12, ReorderAt: 75, Target: 100},
		{Supplier: "Valley", Item: "pear", PackSize: 6, ReorderAt: 40, Target: 60},
	}
	all, err := catalog.Products("")
	if err != nil || !slices.Equal(all, want) {
		t.Fatalf("all products = %v, %v; want %v, nil", all, err, want)
	}
	valley, err := catalog.Products("Valley")
	if err != nil || !slices.Equal(valley, want[1:]) {
		t.Fatalf("Valley products = %v, %v; want %v, nil", valley, err, want[1:])
	}
	if _, err := catalog.Products("Ridge"); !errors.Is(err, supplier.ErrUnknownSupplier) {
		t.Fatalf("unknown supplier: %v", err)
	}
}

func TestRejectInvalidCatalog(t *testing.T) {
	for name, input := range map[string]string{
		"missing header":   "Valley,pear,6,40,60\n",
		"swapped columns":  "item,supplier,pack_size,reorder_at,target\npear,Valley,6,40,60\n",
		"short row":        header + "Valley,pear,6,40\n",
		"blank supplier":   header + " ,pear,6,40,60\n",
		"blank item":       header + "Valley,,6,40,60\n",
		"zero pack":        header + "Valley,pear,0,40,60\n",
		"fractional pack":  header + "Valley,pear,2.5,40,60\n",
		"negative trigger": header + "Valley,pear,6,-1,60\n",
		"invalid trigger":  header + "Valley,pear,6,x,60\n",
		"unreachable fill": header + "Valley,pear,6,40,40\n",
		"two supply rules": header + "Valley,pear,6,40,60\nRidge,pear,8,0,16\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := supplier.ReadCatalog(strings.NewReader(input)); err == nil {
				t.Fatal("accepted invalid catalog")
			}
		})
	}
}

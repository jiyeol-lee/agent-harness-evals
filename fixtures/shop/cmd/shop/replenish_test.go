package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/shop/supplier"
)

const exampleCatalog = "../../examples/suppliers.csv"

func TestReplenishReportsWithoutChangingStock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "warehouse.json")
	const counts = `{"apple":98,"pear":50}`
	if err := os.WriteFile(path, []byte(counts), 0o600); err != nil {
		t.Fatal(err)
	}
	const header = "supplier,item,on_hand,target,pack_size,packs,units\n"
	const apple = "Orchard,apple,98,118,10,2,20\n"
	const valley = "Valley,pear,50,65,6,3,18\nValley,plum,0,16,8,2,16\n"
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{exampleCatalog}, header + apple + valley},
		{[]string{exampleCatalog, "Orchard"}, header + apple},
		{[]string{exampleCatalog, "Valley"}, header + valley},
	} {
		var out strings.Builder
		if err := replenish(path, tc.args, &out); err != nil {
			t.Fatal(err)
		}
		if got := out.String(); got != tc.want {
			t.Errorf("replenish %v:\n%s\nwant:\n%s", tc.args, got, tc.want)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != counts {
		t.Fatalf("stock file = %q, %v; want %q, nil", data, err, counts)
	}
}

func TestReplenishKnownSupplierWithNothingDue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "warehouse.json")
	if err := run(path, "", "init", nil); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := replenish(path, []string{exampleCatalog, "Orchard"}, &out); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "supplier,item,on_hand,target,pack_size,packs,units\n" {
		t.Fatalf("expected only a header, got %q", got)
	}
	err := run(path, "", "replenish", []string{exampleCatalog, "Ridge"})
	if !errors.Is(err, supplier.ErrUnknownSupplier) {
		t.Fatalf("unknown supplier: %v", err)
	}
}

func TestReplenishRejectsInvalidRequestsBeforePrinting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "warehouse.json")
	if err := run(path, "", "init", nil); err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(dir, "invalid.csv")
	const rows = "supplier,item,pack_size,reorder_at,target\nHill,plum,6,0,8\nHill,lime,0,0,5\n"
	if err := os.WriteFile(bad, []byte(rows), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{nil, {exampleCatalog, "Valley", "Orchard"}, {bad}, {exampleCatalog, "Ridge"}} {
		var out strings.Builder
		err := replenish(path, args, &out)
		if err == nil || out.Len() > 0 {
			t.Errorf("replenish %v = %q, %v; want no output and an error", args, out.String(), err)
		}
	}
}

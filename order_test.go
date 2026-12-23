package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"example.com/tally/stock"
)

func TestOrderAboveStockLeavesCountUnchanged(t *testing.T) {
	path := filepath.Join(t.TempDir(), "warehouse.json")
	if err := run(path, "init", nil); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	err = run(path, "order", []string{"apple", "101"})
	if !errors.Is(err, stock.ErrInsufficientStock) {
		t.Fatalf("order apple 101 = %v, want ErrInsufficientStock", err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Errorf("stock file changed to %q", after)
	}
}

func TestOrderSellsLastApple(t *testing.T) {
	path := filepath.Join(t.TempDir(), "warehouse.json")
	if err := run(path, "init", nil); err != nil {
		t.Fatal(err)
	}
	for _, qty := range []string{"99", "1"} {
		if err := run(path, "order", []string{"apple", qty}); err != nil {
			t.Fatalf("order apple %s: %v", qty, err)
		}
	}
	s, err := stock.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Count("apple"); got != 0 {
		t.Fatalf("Count(apple) = %d, want 0", got)
	}
}

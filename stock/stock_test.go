package stock

import (
	"path/filepath"
	"testing"
)

func TestAddAccumulates(t *testing.T) {
	s := New()
	s.Add("apple", 3)
	s.Add("apple", 2)

	if got := s.Count("apple"); got != 5 {
		t.Fatalf("Count(apple) = %d, want 5", got)
	}
}

func TestRemove(t *testing.T) {
	s := New()
	s.Add("apple", 10)

	if err := s.Remove("apple", 3); err != nil {
		t.Fatal(err)
	}
	if got := s.Count("apple"); got != 7 {
		t.Fatalf("Count(apple) = %d, want 7", got)
	}
}

func TestRemoveUnknown(t *testing.T) {
	s := New()

	if err := s.Remove("pear", 1); err != ErrUnknownItem {
		t.Fatalf("Remove(pear) = %v, want ErrUnknownItem", err)
	}
}

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stock.json")
	s := New()
	s.Add("apple", 4)
	if err := s.Save(path); err != nil {
		t.Fatal(err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if n := got.Count("apple"); n != 4 {
		t.Fatalf("Count(apple) after Load = %d, want 4", n)
	}
}

func TestRemoveRejectsOversell(t *testing.T) {
	s := New()
	s.Add("apple", 100)

	if err := s.Remove("apple", 101); err != ErrInsufficientStock {
		t.Fatalf("Remove(apple, 101) = %v, want ErrInsufficientStock", err)
	}
	if got := s.Count("apple"); got != 100 {
		t.Fatalf("Count(apple) after rejected removal = %d, want 100", got)
	}
	if err := s.Remove("apple", 100); err != nil {
		t.Fatalf("Remove(apple, 100) = %v, want nil", err)
	}
	if got := s.Count("apple"); got != 0 {
		t.Fatalf("Count(apple) = %d, want 0", got)
	}
}

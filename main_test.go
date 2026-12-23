package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"example.com/tally/stock"
)

func writeInput(t *testing.T, dir, name, data string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestListPrintsItemsSortedByName(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stock string
		want  string
	}{
		{"mixed", `{"plum":0,"pear":5,"apple":12,"Zucchini":3}`, "Zucchini: 3\napple: 12\npear: 5\nplum: 0\n"},
		{"empty", `{}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := stock.Load(writeInput(t, t.TempDir(), "warehouse.json", tc.stock))
			if err != nil {
				t.Fatal(err)
			}
			var output bytes.Buffer
			if err := runList(s, nil, &output); err != nil {
				t.Fatal(err)
			}
			if got := output.String(); got != tc.want {
				t.Errorf("list = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestListLeavesStockFileUntouched(t *testing.T) {
	const before = `{"pear":5,"apple":12}`
	path := writeInput(t, t.TempDir(), "warehouse.json", before)
	if err := run(path, "list", nil); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != before {
		t.Errorf("stock file changed to %q", after)
	}
}

func TestListRejectsArguments(t *testing.T) {
	path := writeInput(t, t.TempDir(), "warehouse.json", `{"apple":12}`)
	if err := run(path, "list", []string{"apple"}); err == nil {
		t.Fatal("accepted an extra argument")
	}
}

func TestListReportsOutputFailure(t *testing.T) {
	s := stock.New()
	s.Add("apple", 12)
	r, w := io.Pipe()
	r.Close()
	defer w.Close()
	if err := runList(s, nil, w); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("list error = %v, want closed pipe", err)
	}
}

func TestReceivePersistsShipment(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "warehouse.json")
	initial := stock.New()
	initial.Add("apple", 10)
	initial.Add("pear", 5)
	if err := initial.Save(path); err != nil {
		t.Fatal(err)
	}
	delivery := writeInput(t, dir, "delivery.csv", "name,qty\napple,3\nplum,2\napple,4\n")
	if err := run(path, "receive", []string{delivery}); err != nil {
		t.Fatal(err)
	}
	s, err := stock.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]int{"apple": 17, "plum": 2, "pear": 5} {
		if got := s.Count(name); got != want {
			t.Errorf("Count(%s) = %d, want %d", name, got, want)
		}
	}
}

func TestSheetLeavesStockFileUntouched(t *testing.T) {
	const before = `{"apple":10}`
	for _, tc := range []struct {
		cmd     string
		rows    string
		wantErr bool
	}{
		{"receive", "apple,3\npear,0\n", true},
		{"audit", "apple,0\n", false},
	} {
		t.Run(tc.cmd, func(t *testing.T) {
			dir := t.TempDir()
			path := writeInput(t, dir, "warehouse.json", before)
			input := writeInput(t, dir, "items.csv", "name,qty\n"+tc.rows)
			err := run(path, tc.cmd, []string{input})
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, want error: %v", err, tc.wantErr)
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(after) != before {
				t.Errorf("stock file changed to %q", after)
			}
		})
	}
}

func TestReceiveNoReceiptOnSaveFailure(t *testing.T) {
	dir := t.TempDir()
	input := writeInput(t, dir, "items.csv", "name,qty\napple,3\n")
	var output bytes.Buffer
	if err := runSheet(dir, stock.New(), "receive", []string{input}, &output); err == nil {
		t.Error("saving to directory succeeded")
	}
	if output.Len() != 0 {
		t.Errorf("printed receipt despite failed save: %q", output.String())
	}
}

func TestReceiveReportsOutputFailureAfterSaving(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "warehouse.json")
	input := writeInput(t, dir, "items.csv", "name,qty\napple,3\n")
	r, w := io.Pipe()
	r.Close()
	defer w.Close()
	err := runSheet(path, stock.New(), "receive", []string{input}, w)
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("receipt error = %v, want closed pipe", err)
	}
	s, err := stock.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Count("apple"); got != 3 {
		t.Fatalf("Count(apple) = %d, want 3", got)
	}
}

func TestReceiveRejectsNullStock(t *testing.T) {
	dir := t.TempDir()
	path := writeInput(t, dir, "warehouse.json", "null")
	input := writeInput(t, dir, "items.csv", "name,qty\napple,3\n")
	if err := run(path, "receive", []string{input}); err == nil {
		t.Fatal("accepted null stock file")
	}
}

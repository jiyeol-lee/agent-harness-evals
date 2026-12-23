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

func TestList(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
	}{
		{"sorted", `{"pear":2,"apple":0,"Plum":12}`, "Plum: 12\napple: 0\npear: 2\n"},
		{"empty", `{}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeInput(t, t.TempDir(), "stock.json", tc.input)
			var out bytes.Buffer
			if err := runWithOutput(path, "list", nil, &out); err != nil {
				t.Fatal(err)
			}
			if got := out.String(); got != tc.want {
				t.Errorf("output = %q, want %q", got, tc.want)
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(after) != tc.input {
				t.Errorf("stock file changed to %q", after)
			}
		})
	}
}

func TestListRejectsExtraArguments(t *testing.T) {
	path := writeInput(t, t.TempDir(), "stock.json", `{"pear":2}`)
	var out bytes.Buffer
	err := runWithOutput(path, "list", []string{"pear"}, &out)
	if err == nil || err.Error() != "usage: list" || out.Len() != 0 {
		t.Fatalf("expected only a usage error, got error %v and output %q", err, out.String())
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

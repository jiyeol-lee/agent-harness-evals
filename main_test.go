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

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "stdout")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	orig := os.Stdout
	os.Stdout = f
	defer func() { os.Stdout = orig }()
	fn()
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestTotalPrintsUnitsAcrossAllItems(t *testing.T) {
	const before = `{"apple":100,"pear":50,"plum":7}`
	path := writeInput(t, t.TempDir(), "warehouse.json", before)
	var err error
	got := captureStdout(t, func() { err = run(path, "total", nil) })
	if err != nil {
		t.Fatal(err)
	}
	if got != "157\n" {
		t.Errorf("total printed %q, want %q", got, "157\n")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != before {
		t.Errorf("stock file changed to %q", after)
	}
}

func TestTotalRejectsArguments(t *testing.T) {
	path := writeInput(t, t.TempDir(), "warehouse.json", `{"apple":100}`)
	var err error
	got := captureStdout(t, func() { err = run(path, "total", []string{"apple"}) })
	if err == nil {
		t.Error("accepted an argument")
	}
	if got != "" {
		t.Errorf("printed %q despite usage error", got)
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

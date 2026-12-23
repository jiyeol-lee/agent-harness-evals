package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func captureStdout(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	runErr := fn()
	os.Stdout = stdout
	w.Close()
	output, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(output), runErr
}

func TestTotalPrintsUnitsAcrossAllItems(t *testing.T) {
	path := filepath.Join(t.TempDir(), "warehouse.json")
	if err := run(path, "init", nil); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	output, err := captureStdout(t, func() error { return run(path, "total", nil) })
	if err != nil {
		t.Fatal(err)
	}
	if output != "150\n" {
		t.Errorf("total printed %q, want %q", output, "150\n")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Errorf("stock file changed to %q", after)
	}
}

func TestTotalRejectsArguments(t *testing.T) {
	path := writeInput(t, t.TempDir(), "warehouse.json", `{"apple":10}`)

	output, err := captureStdout(t, func() error { return run(path, "total", []string{"apple"}) })
	if err == nil {
		t.Error("accepted an argument")
	}
	if output != "" {
		t.Errorf("printed %q despite the usage error", output)
	}
}

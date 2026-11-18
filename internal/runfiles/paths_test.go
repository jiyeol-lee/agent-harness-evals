package runfiles

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRecordLookup(t *testing.T) {
	tmp, data := t.TempDir(), t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	legacy := filepath.Join(tmp, "evals-my-run")
	current := filepath.Join(data, "agentic-coding-tool/runs/my-run/records")
	check := func(want string) {
		t.Helper()
		got, err := Records(tmp, "my-run")
		if err != nil || got != want {
			t.Fatalf("lookup: %q %v, want %q", got, err, want)
		}
	}
	if err := os.Mkdir(legacy, 0700); err != nil {
		t.Fatal(err)
	}
	check(legacy)
	if err := os.MkdirAll(current, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := Records(tmp, "my-run"); err == nil {
		t.Fatal("silently chose between two different runs")
	}
	if err := os.Remove(legacy); err != nil {
		t.Fatal(err)
	}
	check(current)
	if err := os.Symlink(current, legacy); err != nil {
		t.Fatal(err)
	}
	check(current)
}

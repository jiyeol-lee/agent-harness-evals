package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"example.com/dispatch/cli"
)

const (
	noon   = "2026-03-01T12:00:00Z"
	expiry = "2026-03-01T12:01:00Z"
)

func run(t *testing.T, path, now string, wantCode int, wantOut string, args ...string) {
	t.Helper()
	var out, stderr bytes.Buffer
	code := cli.Run(append([]string{"-f", path, "-now", now}, args...), &out, &stderr)
	if code != wantCode || out.String() != wantOut || (code == 0) != (stderr.Len() == 0) {
		t.Fatalf("%v: got exit %d, stdout %q, stderr %q; want exit %d, stdout %q",
			args, code, out.String(), stderr.String(), wantCode, wantOut)
	}
}

func TestReadyCountsAcrossInvocations(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jobs.json")
	run(t, path, noon, 0, "", "init")
	run(t, path, noon, 0, "2\n", "count", "mail")
	run(t, path, noon, 0, "1\n", "count", "reports")
	run(t, path, noon, 0, "", "enqueue", "logs", "rotate")
	run(t, path, noon, 0, "rotate:1\n", "claim", "logs")
	run(t, path, noon, 0, "0\n", "count", "logs")
	run(t, path, expiry, 0, "1\n", "count", "logs")
	run(t, path, expiry, 1, "", "ack", "rotate:1")
	run(t, path, expiry, 0, "rotate:2\n", "claim", "logs")
	run(t, path, expiry, 0, "", "ack", "rotate:2")
	run(t, path, expiry, 0, "0\n", "count", "logs")
}

func TestReleasePersistsAttempts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jobs.json")
	run(t, path, noon, 0, "", "init")
	for _, token := range []string{"rollup:1", "rollup:2", "rollup:3"} {
		run(t, path, noon, 0, token+"\n", "claim", "reports")
		run(t, path, noon, 0, "", "release", token)
	}
	run(t, path, noon, 1, "", "claim", "reports")
	run(t, path, noon, 0, "0\n", "count", "reports")
}

func TestInvalidCommandsLeaveLeaseIntact(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jobs.json")
	run(t, path, noon, 1, "", "claim", "mail")
	run(t, path, noon, 0, "", "init")
	run(t, path, noon, 0, "receipt-1:1\n", "claim", "mail")
	run(t, path, "yesterday", 1, "", "ack", "receipt-1:1")
	run(t, path, noon, 1, "", "release", "receipt-1:2")
	run(t, path, noon, 1, "", "enqueue", "other", "receipt-1")
	run(t, path, noon, 1, "", "init", "unexpected")
	run(t, path, noon, 0, "", "ack", "receipt-1:1")
	run(t, path, expiry, 0, "1\n", "count", "mail")
}

func TestCorruptFileIsNotReplaced(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jobs.json")
	if err := os.WriteFile(path, []byte("broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	run(t, path, noon, 1, "", "enqueue", "mail", "receipt")
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "broken" {
		t.Fatalf("after failed enqueue: got %q, %v", data, err)
	}
}

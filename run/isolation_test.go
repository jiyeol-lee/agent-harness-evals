package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func isolatedOptions(t *testing.T) options {
	t.Helper()
	wrap, err := exec.LookPath("bwrap")
	if err != nil {
		t.Skip("requires bubblewrap")
	}
	if err := exec.Command(wrap, "--unshare-pid", "--ro-bind", "/", "/", "true").Run(); err != nil {
		t.Skipf("PID namespaces unavailable: %v", err)
	}
	tmp := t.TempDir()
	home := filepath.Join(tmp, "home")
	data := filepath.Join(home, ".local/share")
	for _, dir := range []string{"worktree", ".config/opencode", ".local/share/opencode/shell/shared", ".local/share/agentic-coding-tool/same"} {
		if err := os.MkdirAll(filepath.Join(home, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", data)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("OPENCODE_CONFIG_DIR", "")
	t.Setenv("OPENCODE_SESSION_ID", "foreign-session")
	t.Setenv("OPENCODE_DB", filepath.Join(data, "opencode", "test.db"))
	t.Setenv("PATH", tmp+string(os.PathListSeparator)+os.Getenv("PATH"))
	return options{timeout: 6 * time.Second, idleTimeout: 3 * time.Second, runID: filepath.Base(tmp)}
}

func TestTrialFilesArePrivate(t *testing.T) {
	t.Run("default", func(t *testing.T) { testTrialFiles(t, false) })
	t.Run("custom", func(t *testing.T) { testTrialFiles(t, true) })
}

func testTrialFiles(t *testing.T, custom bool) {
	opts := isolatedOptions(t)
	home := os.Getenv("HOME")
	if custom {
		t.Setenv("XDG_DATA_HOME", t.TempDir())
	}
	if err := os.MkdirAll(tmpRoot, 0755); err != nil {
		t.Fatal(err)
	}
	group, err := os.MkdirTemp(tmpRoot, "private-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(group) })
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(group, "config"))
	if err := os.MkdirAll(filepath.Join(group, "config/opencode"), 0700); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(group, "config/opencode/AGENTS.md")
	if err := os.WriteFile(marker, []byte("config"), 0600); err != nil {
		t.Fatal(err)
	}
	const stub = `#!/bin/bash
set -eu
if [ "$1" = debug ]
then
  echo "$OPENCODE_DB"
  exit
fi
test "$1" = run
test "$2" = --standalone
test -z "${OPENCODE_SESSION_ID-}"
test "$OPENCODE_DB" = "$HOME/.local/share/opencode/test.db"
test "$(cat "$XDG_CONFIG_HOME/opencode/AGENTS.md")" = config
test ! -e "$HOME/.local/share/agentic-coding-tool/same/decisions.tsv"
test ! -e "$HOME/.local/share/opencode/shell/shared/host.out"
test ! -e "$HOME/worktree/host"
test ! -e /tmp/agentic-coding-tool/host-marker-"$MARKER"
test ! -e "$PEER"
mkdir -p "$XDG_DATA_HOME/agentic-coding-tool/same" "$XDG_DATA_HOME/opencode/shell/shared"
files=("$XDG_DATA_HOME/agentic-coding-tool/same/decisions.tsv" "$XDG_DATA_HOME/opencode/shell/shared/same.out" /tmp/agentic-coding-tool/same "$HOME/worktree/same" "$TMPDIR/temp" "$XDG_STATE_HOME/probe")
if [ "${!#}" = first ]
then
  for f in "${files[@]}"
  do
    test ! -e "$f"
    bash -c 'printf "%s" "$PWD" > "$1"' child "$f"
  done
else
  for f in "${files[@]}"
  do
    test "$(cat "$f")" = "$PWD"
  done
  test "$(cat "$HOME/.local/share/opencode/shell/shared/"*.out)" = "$PWD"
  test -d "$PWD.origin.git"
fi
printf '{"type":"step_finish","sessionID":"ses_%s","part":{"reason":"stop"}}\n' "$(basename "$PWD")"
`
	bin := filepath.Join(filepath.Dir(home), "opencode")
	if err := os.WriteFile(bin, []byte(stub), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MARKER", filepath.Base(group))
	hostMarker := filepath.Join(tmpRoot, "host-marker-"+filepath.Base(group))
	t.Cleanup(func() { os.Remove(hostMarker) })
	for _, f := range []string{hostMarker, filepath.Join(home, "worktree/host"), filepath.Join(home, ".local/share/agentic-coding-tool/same/decisions.tsv"), filepath.Join(home, ".local/share/opencode/shell/shared/host.out")} {
		if err := os.WriteFile(f, []byte("host"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PEER", filepath.Join(group, "hidden"))
	if err := os.WriteFile(os.Getenv("PEER"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, run := range []string{"first", "later"} {
		opts.runID = run
		if err := opts.prepareIsolation(); err != nil {
			t.Fatal(err)
		}
		logDir, err := opts.createLogDir(group)
		if err != nil {
			t.Fatal(err)
		}
		sc := scenario{id: 18, prompts: []string{"first", "follow-up"}}
		var wg sync.WaitGroup
		results := make([]result, 3)
		for i := range results {
			sandbox, err := os.MkdirTemp(group, "repo-")
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(sandbox+".origin.git", 0700); err != nil {
				t.Fatal(err)
			}
			wg.Go(func() {
				r := result{sc: sc, repeat: i + 1, sandbox: sandbox}
				r.note = runAgent(opts, logDir, sc, i+1, "", &r)
				results[i] = r
			})
		}
		wg.Wait()
		for _, r := range results {
			if r.note != "" || r.turn != 2 {
				t.Fatalf("trial %d: %s (%s)", r.repeat, r.note, readTestFile(t, filepath.Join(logDir, fmt.Sprintf("018-%d.err", r.repeat))))
			}
			for _, other := range dirs {
				if other == r.artifacts {
					t.Fatal("reused artifacts")
				}
			}
			dirs = append(dirs, r.artifacts)
			if r.grade().Artifacts != r.artifacts {
				t.Fatal("missing artifact location")
			}
			for _, name := range []string{"data/agentic-coding-tool/same/decisions.tsv", "data/opencode/shell/shared/same.out", "scratch/same", "worktree/same"} {
				path := filepath.Join(r.artifacts, name)
				if got := readTestFile(t, path); got != r.sandbox {
					t.Errorf("%s contains %q, want %q", path, got, r.sandbox)
				}
			}
		}
	}
	if got := readTestFile(t, filepath.Join(home, ".local/share/agentic-coding-tool/same/decisions.tsv")); got != "host" {
		t.Error("host log modified")
	}
	if got := readTestFile(t, filepath.Join(home, ".local/share/opencode/shell/shared/host.out")); got != "host" {
		t.Error("host output modified")
	}
	if os.Getenv("OPENCODE_SESSION_ID") != "foreign-session" {
		t.Fatal("parent environment changed")
	}
	if _, err := opts.createLogDir(t.TempDir()); err == nil {
		t.Fatal("overwrote a previous run after temporary log cleanup")
	}
}

func TestRejectHiddenDatabase(t *testing.T) {
	opts := isolatedOptions(t)
	bin := filepath.Join(filepath.Dir(os.Getenv("HOME")), "opencode")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho \"$OPENCODE_DB\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, db := range []string{":memory:", filepath.Join(tmpRoot, "lost.db"), filepath.Join(os.Getenv("XDG_DATA_HOME"), "agentic-coding-tool", "db")} {
		t.Setenv("OPENCODE_DB", db)
		if err := opts.prepareIsolation(); err == nil {
			t.Errorf("accepted hidden database %s", db)
		}
	}
}

func TestRunIDBoundaries(t *testing.T) {
	parent := t.TempDir()
	for _, id := range []string{"", "/abs", "..", ".", "abc/def", "runs/../secret"} {
		if _, err := (options{runID: id, buildOnly: true}).createLogDir(parent); err == nil {
			t.Fatalf("accepted %q", id)
		}
	}
	opts := options{runID: "build-only", buildOnly: true}
	t.Setenv("PATH", "")
	dir, err := opts.createLogDir(parent)
	if err != nil || dir != filepath.Join(parent, "evals-build-only") {
		t.Fatalf("offline directory %q: %v", dir, err)
	}
	if _, err := opts.createLogDir(parent); err == nil {
		t.Fatal("reused existing build directory")
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(data))
}

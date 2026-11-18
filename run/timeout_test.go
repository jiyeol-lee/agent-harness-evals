package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAgentDeadlines(t *testing.T) {
	for _, tc := range []struct {
		timeout, idle time.Duration
		want          string
	}{
		{time.Second, 30 * time.Millisecond, "no output for 30ms"},
		{30 * time.Millisecond, 0, "prompt exceeded 30ms"},
	} {
		var transcript strings.Builder
		err := runTurn(options{timeout: tc.timeout, idleTimeout: tc.idle}, &transcript, func(ctx context.Context, out io.Writer) error {
			fmt.Fprint(out, load)
			<-ctx.Done()
			return ctx.Err()
		})
		if err == nil || err.Error() != tc.want || transcript.String() != load {
			t.Fatalf("got %v with output %q", err, transcript.String())
		}
	}
}

func TestForcedStopClosesDescendantOutput(t *testing.T) {
	opts := isolatedOptions(t)
	bin := filepath.Join(filepath.Dir(os.Getenv("HOME")), "opencode")
	const stubborn = `#!/bin/sh
if [ "$1" = debug ]
then
  echo "$OPENCODE_DB"
  exit
fi
trap '' INT
setsid sh -c 'echo -n ready
cat' <&0 &
wait
`
	if err := os.WriteFile(bin, []byte(stubborn), 0700); err != nil {
		t.Fatal(err)
	}
	if err := opts.prepareIsolation(); err != nil {
		t.Fatal(err)
	}
	if _, err := opts.createLogDir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	dir, err := opts.isolation.createTrial(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	in, hold, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	defer hold.Close()
	out, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	cmd := opts.isolation.command(ctx, t.TempDir(), dir, []string{"run"})
	cmd.Stdin, cmd.Stdout, cmd.Stderr = in, writer, os.Stderr
	cmd.WaitDelay = 150 * time.Millisecond
	finished := make(chan error, 1)
	go func() {
		err := runIsolated(cmd)
		writer.Close()
		finished <- err
	}()
	if err := out.SetReadDeadline(time.Now().Add(4 * time.Second)); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 5)
	if _, err := io.ReadFull(out, buf); err != nil || string(buf) != "ready" {
		t.Fatalf("child startup %q %v", buf, err)
	}
	cancel()
	if err := <-finished; err == nil {
		t.Fatal("stubborn client returned success")
	}
	if _, err := out.Read(buf); err != io.EOF {
		t.Fatalf("descendant retained output after cancellation: %v", err)
	}
}

func TestSilentAgent(t *testing.T) {
	if os.Getenv("EVAL_SILENT_CHILD") == "1" {
		interrupt := make(chan os.Signal, 1)
		signal.Notify(interrupt, os.Interrupt)
		fmt.Print(load)
		<-interrupt
		fmt.Fprintln(os.Stderr, "interrupted")
		return
	}
	opts := isolatedOptions(t)
	dir := t.TempDir()
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("EVAL_SILENT_CHILD", "1")
	t.Setenv("EVAL_TEST_BINARY", binary)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	const stub = `#!/bin/sh
if [ "$1" = debug ]
then
  echo "$OPENCODE_DB"
  exit
fi
exec "$EVAL_TEST_BINARY" -test.run=^TestSilentAgent$
`
	if err := os.WriteFile(filepath.Join(dir, "opencode"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := opts.prepareIsolation(); err != nil {
		t.Fatal(err)
	}
	logDir, err := opts.createLogDir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	opts.timeout, opts.idleTimeout = 4*time.Second, 300*time.Millisecond
	sc := scenario{id: 1, prompts: []string{"first", "follow-up"}}
	r := result{sc: sc, sandbox: dir}
	r.note = runAgent(opts, logDir, sc, 1, "", &r)
	if !strings.Contains(r.note, "prompt 1: no output for 300ms") || r.grade().Verdict != "incomplete" || r.session != "ses_1" {
		t.Fatalf("silent trial: %+v", r)
	}
	stderr, err := os.ReadFile(filepath.Join(logDir, "001-1.err"))
	if err != nil || !strings.Contains(string(stderr), "interrupted") {
		t.Fatalf("expected graceful interrupt, stderr=%q err=%v", stderr, err)
	}
}

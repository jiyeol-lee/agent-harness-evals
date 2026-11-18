package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/jiyeol-lee/agent-harness-evals/internal/runfiles"
)

type isolation struct {
	database, root string
	mounts         []mount
	config, client string
}

type mount struct {
	subdir, target string
}

func masked(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && filepath.IsLocal(rel)
}

func (opts *options) prepareIsolation() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	data, err := runfiles.DataHome()
	if err != nil {
		return err
	}
	config := os.Getenv("OPENCODE_CONFIG_DIR")
	if config == "" {
		configHome := os.Getenv("XDG_CONFIG_HOME")
		if configHome == "" {
			configHome = filepath.Join(home, ".config")
		}
		config = filepath.Join(configHome, "opencode")
	}
	// OpenCode stores accounts and sessions together. Resolve the installed
	// database before changing XDG_DATA_HOME; never copy it into a trial.
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	client, err := exec.LookPath("opencode")
	if err != nil {
		return err
	}
	out, err := exec.CommandContext(ctx, client, "debug", "paths", "db").Output()
	if err != nil {
		return fmt.Errorf("resolve OpenCode database: %w", err)
	}
	db := strings.TrimSpace(string(out))
	if !filepath.IsAbs(db) {
		return fmt.Errorf("opencode debug paths db must return an absolute database path")
	}
	if err := exec.CommandContext(ctx, "bwrap", "--unshare-pid", "--as-pid-1", "--ro-bind", "/", "/", "--", "true").Run(); err != nil {
		return fmt.Errorf("live runs require bubblewrap with PID namespaces: %w", err)
	}
	s := isolation{
		database: db, root: runfiles.RunDir(data, opts.runID), client: client,
		mounts: []mount{{"scratch", tmpRoot}, {"worktree", filepath.Join(home, "worktree")}},
	}
	// A tool can spell out ~/.local/share even with a custom data home.
	homes := []string{data}
	if standard := filepath.Join(home, ".local/share"); standard != homes[0] {
		homes = append(homes, standard)
	}
	for _, dir := range homes {
		s.mounts = append(s.mounts, mount{"default", filepath.Join(dir, "agentic-coding-tool")})
		for _, name := range []string{"shell", "tool-output"} {
			s.mounts = append(s.mounts, mount{filepath.Join("data/opencode", name), filepath.Join(dir, "opencode", name)})
		}
	}
	for _, m := range s.mounts {
		if masked(db, m.target) {
			return fmt.Errorf("OpenCode database %s would be hidden by %s; choose a database outside trial storage", db, m.target)
		}
		if masked(config, m.target) {
			s.config = config
		}
	}
	opts.isolation = s
	return nil
}

func (opts options) createLogDir(tmp string) (string, error) {
	id := opts.runID
	if !runfiles.ValidID(id) {
		return "", fmt.Errorf("invalid run ID %q", id)
	}
	if err := os.MkdirAll(tmp, 0755); err != nil {
		return "", err
	}
	path := filepath.Join(tmp, "evals-"+id)
	if opts.buildOnly {
		return path, os.Mkdir(path, 0700)
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		if err != nil {
			return "", err
		}
		return "", fmt.Errorf("%s already exists", path)
	}
	root := opts.isolation.root
	if err := os.MkdirAll(filepath.Dir(root), 0700); err != nil {
		return "", err
	}
	if err := os.Mkdir(root, 0700); err != nil {
		return "", err
	}
	records := filepath.Join(root, "records")
	if err := os.Mkdir(records, 0700); err != nil {
		return "", err
	}
	// Keep the existing log address without copying evidence or exposing
	// the records directory in the agent's scratch mount.
	return records, os.Symlink(records, path)
}

func (s isolation) createTrial(id, repeat int) (string, error) {
	dir := filepath.Join(s.root, fmt.Sprintf("%03d-%d", id, repeat))
	if err := os.Mkdir(dir, 0700); err != nil {
		return "", err
	}
	for _, sub := range []string{"data/agentic-coding-tool", "data/opencode/shell", "data/opencode/tool-output", "default", "scratch/state", "worktree"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0700); err != nil {
			return "", err
		}
	}
	return dir, nil
}

func (s isolation) command(ctx context.Context, workspace, artifacts string, args []string) *exec.Cmd {
	data := filepath.Join(artifacts, "data")
	// Tools also use literal paths. Mask old runs, sibling files and host
	// output globs, then expose only this checkout and its own data home.
	flags := []string{
		"--die-with-parent", "--unshare-pid", "--as-pid-1", "--info-fd", "3", "--dev-bind", "/", "/", "--proc", "/proc",
		"--unsetenv", "OPENCODE_SESSION_ID",
	}
	for _, m := range s.mounts {
		flags = append(flags, "--bind", filepath.Join(artifacts, m.subdir), m.target)
	}
	flags = append(flags,
		"--bind", workspace, workspace,
		"--bind-try", workspace+".origin.git", workspace+".origin.git",
		"--bind", data, data,
	)
	if s.config != "" {
		flags = append(flags, "--ro-bind", s.config, s.config)
	}
	for _, m := range s.mounts {
		if masked(s.client, m.target) {
			flags = append(flags, "--ro-bind", s.client, s.client)
			break
		}
	}
	flags = append(flags, "--chdir", workspace, "--", s.client)
	cmd := exec.CommandContext(ctx, "bwrap", append(flags, args...)...)
	cmd.Dir = workspace
	cmd.Env = append(cmd.Environ(), "XDG_DATA_HOME="+data, "XDG_STATE_HOME="+filepath.Join(tmpRoot, "state"),
		"OPENCODE_DB="+s.database, "TMPDIR="+tmpRoot, "TMP="+tmpRoot, "TEMP="+tmpRoot)
	cmd.WaitDelay = 15 * time.Second
	return cmd
}

// SIGINT to bwrap itself tears down the namespace without giving OpenCode
// a chance to interrupt its session. With --as-pid-1, child-pid is the CLI.
func runIsolated(cmd *exec.Cmd) error {
	info, child, err := os.Pipe()
	if err != nil {
		return err
	}
	defer info.Close()
	defer child.Close()
	cmd.ExtraFiles = []*os.File{child}
	cmd.Cancel = func() error {
		var status struct {
			PID int `json:"child-pid"`
		}
		if err := info.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
			return err
		}
		if err := json.NewDecoder(info).Decode(&status); err != nil || status.PID <= 1 {
			return cmd.Process.Kill()
		}
		p, err := os.FindProcess(status.PID)
		if err != nil {
			return err
		}
		defer p.Release()
		return p.Signal(os.Interrupt)
	}
	return cmd.Run()
}

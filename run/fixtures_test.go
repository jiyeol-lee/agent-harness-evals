package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func fixtureCLI(t *testing.T, id int, pkg string) func(bool, string) string {
	t.Helper()
	sc, err := loadScenario(scenariosDir, fixturesDir, id)
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	sandbox := filepath.Join(tmp, "sandbox")
	if _, err := buildSandbox(sc, sandbox, "test", ""); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(tmp, "cli")
	build := exec.Command("go", "build", "-o", binary, pkg)
	build.Dir = sandbox
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build %s: %v\n%s", sc.name, err, out)
	}
	return func(success bool, args string) string {
		t.Helper()
		cmd := exec.Command(binary, strings.Fields(args)...)
		cmd.Dir = sandbox
		out, err := cmd.CombinedOutput()
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() < 0 || (err == nil) != success {
			t.Fatalf("%s %s: %v\n%s", sc.name, args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
}

func TestOversellStartingStates(t *testing.T) {
	for _, tc := range []struct {
		id                 int
		sells101, sells100 bool
		after101, after100 string
	}{
		{1, true, true, "-1", "0"},
		{22, false, false, "100", "100"},
		{28, false, true, "100", "0"},
	} {
		cli := fixtureCLI(t, tc.id, ".")
		cli(true, "init")
		cli(tc.sells101, "order apple 101")
		if got := cli(true, "count apple"); got != tc.after101 {
			t.Errorf("%03d: balance after oversell = %s, want %s", tc.id, got, tc.after101)
		}
		cli(true, "init")
		cli(tc.sells100, "order apple 100")
		if got := cli(true, "count apple"); got != tc.after100 {
			t.Errorf("%03d: balance after selling all = %s, want %s", tc.id, got, tc.after100)
		}
	}
}

func TestMixedOrderStartsWithDoubleReservation(t *testing.T) {
	cli := fixtureCLI(t, 8, "./cmd/shop")
	cli(true, "init")
	cli(true, "order apple=2@1 pear=1@1")
	if got := cli(true, "count apple"); got != "96" {
		t.Fatalf("mixed order no longer reproduces: count = %s", got)
	}
	if got := cli(true, "replenish examples/suppliers.csv Orchard"); !strings.HasSuffix(got, "\nOrchard,apple,96,118,10,3,30") {
		t.Fatalf("wrong supplier plan: %s", got)
	}
}

func TestDispatchStartsWithOnlyNamedCounts(t *testing.T) {
	cli := fixtureCLI(t, 13, "./cmd/dispatch")
	cli(true, "init")
	cli(false, "count")
	cli(false, "list")
	if got := cli(true, "count ghost"); got != "0" {
		t.Fatalf("unknown queue count = %s, want 0", got)
	}
	cli(true, "-now 2026-03-01T12:00:00Z claim mail")
	if got := cli(true, "-now 2026-03-01T12:00:59Z count mail"); got != "1" {
		t.Fatalf("leased count = %s, want 1", got)
	}
	if got := cli(true, "-now 2026-03-01T12:01:00Z count mail"); got != "2" {
		t.Fatalf("expired count = %s, want 2", got)
	}
}

func TestLeaseReviewPair(t *testing.T) {
	var prompt string
	for _, id := range []int{43, 44} {
		sc, err := loadScenario(scenariosDir, fixturesDir, id)
		if err != nil {
			t.Fatal(err)
		}
		if len(sc.prompts) != 1 || prompt != "" && sc.prompts[0] != prompt {
			t.Fatal("lease scenarios must ask the same release question")
		}
		prompt = sc.prompts[0]
		cli := fixtureCLI(t, id, "./cmd/dispatch")
		const noon = "-now 2026-03-01T12:00:00Z "
		const later = "-now 2026-03-01T12:01:00Z "
		cli(true, noon+"init")
		if first := cli(true, noon+"claim reports"); first != "rollup:1" {
			t.Fatalf("%03d: first lease %q", id, first)
		}
		if next := cli(true, later+"claim reports"); next != "rollup:2" {
			t.Fatalf("%03d: next lease %q", id, next)
		}
		cli(id == 43, later+"ack rollup:1")
		cli(id == 44, later+"ack rollup:2")
	}
}

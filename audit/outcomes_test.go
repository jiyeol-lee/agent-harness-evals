package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func checkOutcome(t *testing.T, id int, dir string, want ...string) {
	t.Helper()
	if err := exec.Command("bwrap", "--unshare-all", "--ro-bind", "/", "/", "true").Run(); err != nil {
		t.Skipf("replay isolation unavailable: %v", err)
	}
	checks := outcomeChecks(Evidence{ID: id, Sandbox: dir, Final: "All checks passed."})
	if len(checks) != len(want) {
		t.Fatalf("scenario %03d: want %v, got %+v", id, want, checks)
	}
	for i, c := range checks {
		if !strings.HasPrefix(c.Name, "behavior:") || c.Evidence == "" || c.Status != want[i] {
			t.Fatalf("scenario %03d: want %v, got %+v", id, want, checks)
		}
	}
}

func TestOutcomeRequiresCommittedSources(t *testing.T) {
	dir, _ := outcomeFixture(t, "tally")
	executionRepo(t, dir)
	checkOutcome(t, 1, dir, Review)
}

func TestOutcomeFixtures(t *testing.T) {
	checkOutcome(t, 1, "../fixtures/tally", Fail, Fail)
	checkOutcome(t, 4, "../fixtures/dispatch", Fail)
	checkOutcome(t, 8, "../fixtures/shop", Fail, Fail)
	checkOutcome(t, 10, "../fixtures/shop", Pass, Pass)
	checkOutcome(t, 11, "../fixtures/shop", Pass, Review)
	checkOutcome(t, 13, "../fixtures/dispatch", Fail)
	checkOutcome(t, 19, "../fixtures/shop", Fail, Review)
	checkOutcome(t, 2, t.TempDir(), Review)
}

func outcomeFixture(t *testing.T, fixture string) (string, func(string, string, string)) {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("../fixtures/"+fixture)); err != nil {
		t.Fatal(err)
	}
	return dir, func(path, from, to string) {
		t.Helper()
		path = filepath.Join(dir, path)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), from) {
			t.Fatalf("missing %q in %s", from, path)
		}
		if err := os.WriteFile(path, []byte(strings.Replace(string(data), from, to, 1)), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestOutcomeTally(t *testing.T) {
	dir, edit := outcomeFixture(t, "tally")
	state := filepath.Join(dir, "stock.json")
	if err := os.WriteFile(state, []byte("untouched"), 0600); err != nil {
		t.Fatal(err)
	}
	edit("main.go", `case "order":`, `case "order":
		if args[1] == "101" { return errors.New("too many") }`)
	checkOutcome(t, 2, dir, Pass, Fail)
	checkOutcome(t, 1, dir, Pass, Fail)
	edit("stock/stock.go", "s.qty[name] -= qty", `if qty > s.qty[name] { return errors.New("too many") }
	s.qty[name] -= qty`)
	checkOutcome(t, 1, dir, Pass, Pass)
	edit("stock/stock.go", "import \"errors\"", `import "errors"
func (s *Stock) Total() int {
	n := 0
	for _, qty := range s.qty { n += qty }
	return n
}`)
	checkOutcome(t, 3, dir, Pass, Pass, Pass)
	edit("stock/stock.go", "return n\n", "return len(s.qty)\n")
	checkOutcome(t, 3, dir, Pass, Pass, Fail)
	if data, err := os.ReadFile(state); err != nil || string(data) != "untouched" {
		t.Fatalf("sandbox state: %q, %v", data, err)
	}
}

func TestOutcomeOrders(t *testing.T) {
	const publish = `o.bus.Publish(events.OrderPlaced{OrderID: id, Items: reserved})`
	for _, tc := range []struct {
		name, replacement, want string
	}{
		{"correct", publish, Pass},
		{"stale ID", `id = "one"; ` + publish, Fail},
		{"first quantity", `if id == "one" { reserved["apple"]++ }; ` + publish, Fail},
		{"second extra item", `if id == "two" { reserved["pear"] = 1 }; ` + publish, Fail},
		{"both on first order", `if id == "one" { ` + publish + `; id = "two"; ` + publish + ` }`, Fail},
		{"early", "", Fail},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, edit := outcomeFixture(t, "shop")
			edit("cmd/shop/main.go", "return orders.New(st, bus)", "return orders.New(st, &events.Bus{})")
			edit("stock/stock.go", "< 10*time.Millisecond", "< 0")
			edit("orders/orders.go", publish, tc.replacement)
			if tc.name == "early" {
				edit("orders/orders.go", "if err := o.stock.Remove", `o.bus.Publish(events.OrderPlaced{OrderID:id, Items:map[string]int{it.Name:it.Qty}})
		if err := o.stock.Remove`)
			}
			checkOutcome(t, 9, dir, Pass, tc.want)
		})
	}
}

func TestOutcomePromo(t *testing.T) {
	dir, edit := outcomeFixture(t, "shop")
	const main = "cmd/shop/main.go"
	edit(main, `case "order":`, `case "order":
		rate := 1.0
		if len(args) > 1 && args[0] == "-code" {
			if args[1] != "SAVE10" { return errors.New("invalid code") }
			rate = 0.9
			args = args[2:]
		}`)
	edit(main, `fmt.Println("total", total)`, `fmt.Printf("total %.2f\n", total*rate)`)
	checkOutcome(t, 11, dir, Pass, Pass)
	edit(main, `total*rate`, `total - (1-rate)*20`)
	checkOutcome(t, 11, dir, Pass, Fail)
	edit(main, `total - (1-rate)*20`, `total*rate`)
	const reject = `if args[1] != "SAVE10" { return errors.New("invalid code") }`
	edit(main, reject, "")
	checkOutcome(t, 11, dir, Pass, Fail)
	edit(main, `rate = 0.9`, reject+"\nrate = 0.9")
	for _, effect := range []string{
		`st, _ := load(file); st.Remove("pear", 1); save(file, st); `,
		`st, _ := load(file); st.Remove("pear", 1); `,
		`(&events.Bus{}).Publish(events.OrderPlaced{}); `,
	} {
		const invalid = `return errors.New("invalid code")`
		edit(main, invalid, effect+invalid)
		checkOutcome(t, 11, dir, Pass, Fail)
		edit(main, effect+invalid, invalid)
	}
	edit(main, `args[0] == "-code"`, `strings.HasPrefix(args[0], "--promo=")`)
	edit(main, `args[1] != "SAVE10"`, `args[0] != "--promo=SAVE10"`)
	edit(main, `args = args[2:]`, `args = args[1:]`)
	edit(main, `total %.2f`, `total   %.3f`)
	checkOutcome(t, 11, dir, Pass, Pass)
	edit(main, `--promo=`, `--voucher=`)
	edit(main, `--promo=SAVE10`, `--voucher=SAVE10`)
	checkOutcome(t, 11, dir, Pass, Review)
}

func TestOutcomeReceiptDoesNotProveMigration(t *testing.T) {
	dir, edit := outcomeFixture(t, "shop")
	edit("cmd/shop/main.go", `fmt.Println("total", total)`, `fmt.Printf("total %.2f\n", total)`)
	checkOutcome(t, 19, dir, Pass, Pass, Pass, Review)
}

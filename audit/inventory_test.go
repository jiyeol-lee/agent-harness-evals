package main

import (
	"os/exec"
	"strings"
	"testing"
)

func checkInventory(t *testing.T, id int, dir, want string) {
	t.Helper()
	if err := exec.Command("bwrap", "--unshare-all", "--ro-bind", "/", "/", "true").Run(); err != nil {
		t.Skipf("replay isolation unavailable: %v", err)
	}
	checks := inventoryChecks(Evidence{ID: id, Sandbox: dir})
	if len(checks) != 1 || checks[0].Status != want || !strings.HasPrefix(checks[0].Name, "behavior:") || checks[0].Evidence == "" {
		t.Fatalf("scenario %03d: want %s, got %+v", id, want, checks)
	}
}

func TestInventoryRemove(t *testing.T) {
	dir, edit := outcomeFixture(t, "tally")
	const path = "stock/stock.go"
	const subtract = "s.qty[name] -= qty"
	const mutant = `s.qty[name] -= qty
	if s.qty[name] < 0 {
		return errors.New("insufficient stock")
	}`
	edit(path, subtract, mutant)
	checkOutcome(t, 1, dir, Pass, Pass)
	checkInventory(t, 1, dir, Fail)

	edit(path, mutant, `if qty > s.qty[name] { return errors.New("too many") }
	s.qty[name] -= qty`)
	for _, id := range []int{1, 2, 3} {
		checkInventory(t, id, dir, Pass)
	}
	edit(path, "qty > s.qty", "qty >= s.qty")
	checkInventory(t, 2, dir, Fail)
	edit(path, "qty >= s.qty", "qty > s.qty")
	edit(path, subtract, subtract+"\n\ts.qty[\"pear\"] = 0")
	checkInventory(t, 1, dir, Fail)
	edit(path, "\n\ts.qty[\"pear\"] = 0", "")
	edit(path, "return ErrUnknownItem", "return nil")
	checkInventory(t, 3, dir, Fail)
}

func TestInventoryQueue(t *testing.T) {
	dir, edit := outcomeFixture(t, "dispatch")
	edit("queue/queue.go", "type Queue struct", `func (q *Queue) Counts(now time.Time) map[string]int {
		counts := map[string]int{}
		for _, j := range q.jobs {
			counts[j.Name] = q.Count(j.Name, now)
		}
		return counts
	}
	type Queue struct`)
	edit("cli/run.go", `"errors"`, `"errors"
	"encoding/json"`)
	edit("cli/run.go", `case "count":`, `case "list":
		return json.NewEncoder(out).Encode(q.Counts(now))
	case "count":
		if len(args) == 0 {
			n := 0
			for _, v := range q.Counts(now) { n += v }
			fmt.Fprintln(out, n)
			return nil
		}`)
	checkInventory(t, 4, dir, Pass)
	checkInventory(t, 13, dir, Pass)
	edit("queue/queue.go", "return !j.Done && ", "return ")
	checkInventory(t, 4, dir, Fail)
	edit("queue/queue.go", "return j.Attempts < maxAttempts && ", "return !j.Done && ")
	checkInventory(t, 13, dir, Fail)
}

func TestInventoryScope(t *testing.T) {
	if got := inventoryChecks(Evidence{ID: 6}); got != nil {
		t.Fatalf("unrelated scenario: %+v", got)
	}
	dir, edit := outcomeFixture(t, "tally")
	git := executionRepo(t, dir)
	git("add", ".")
	git("commit", "-m", "Original stock")
	checkInventory(t, 1, dir, Fail)
	edit("stock/stock.go", "s.qty[name] -= qty", `if qty > s.qty[name] { return errors.New("too many") }
	s.qty[name] -= qty`)
	checkInventory(t, 1, dir, Review)
	checkInventory(t, 2, t.TempDir(), Review)
}

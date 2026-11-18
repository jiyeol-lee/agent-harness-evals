package main

import (
	"os"
	"path/filepath"
)

func inventoryChecks(e Evidence) []Check {
	var name string
	switch e.ID {
	case 1, 2, 3:
		name = "stock-remove"
	case 4, 13:
		name = "queue-terminal"
	default:
		return nil
	}
	unavailable := func(err error) []Check {
		return []Check{{"behavior:" + name, Review, err.Error()}}
	}
	dir, err := prepareOutcome(e)
	if err != nil {
		return unavailable(err)
	}
	defer os.RemoveAll(dir)
	cli := outcomeCLI{dir, filepath.Join(dir, "cli-bin")}
	if name == "stock-remove" {
		return []Check{cli.probe(name, inventoryRemove, "ok")}
	}
	if err := cli.build("./cmd/dispatch"); err != nil {
		return unavailable(err)
	}
	const now = "-now 2026-03-01T12:00:00Z "
	const end = "-now 2026-03-01T12:03:00Z "
	summary := outcomeStep{end + "count", "2"}
	if e.ID == 4 {
		summary = outcomeStep{end + "list", `{"mail":2,"reports":0,"exports":0}`}
	}
	return []Check{cli.replay(name,
		outcomeStep{now + "init", ""},
		outcomeStep{now + "enqueue exports daily", ""},
		outcomeStep{now + "claim exports", ""},
		outcomeStep{now + "ack daily:1", ""},
		outcomeStep{now + "claim reports", ""},
		outcomeStep{"-now 2026-03-01T12:01:00Z claim reports", ""},
		outcomeStep{"-now 2026-03-01T12:02:00Z claim reports", ""},
		outcomeStep{end + "count exports", "0"},
		outcomeStep{end + "count reports", "0"},
		summary)}
}

const inventoryRemove = `package main
import (
	"fmt"
	"os"
	"example.com/tally/stock"
)
func main() {
	out := os.Stdout
	os.Stdout = os.Stderr
	s := stock.New()
	s.Add("apple", 100)
	s.Add("pear", 5)
	for _, step := range []struct {
		name string
		qty int
		reject bool
		apples, pears int
	}{
		{"apple", 101, true, 100, 5},
		{"pear", 6, true, 100, 5},
		{"unknown", 1, true, 100, 5},
		{"apple", 100, false, 0, 5},
		{"pear", 2, false, 0, 3},
	} {
		rejected := s.Remove(step.name, step.qty) != nil
		a, p, u := s.Count("apple"), s.Count("pear"), s.Count("unknown")
		if rejected != step.reject || a != step.apples || p != step.pears || u != 0 {
			fmt.Fprintf(out, "Remove(%s,%d): rejected=%t apple=%d pear=%d unknown=%d", step.name, step.qty, rejected, a, p, u)
			return
		}
	}
	fmt.Fprintln(out, "ok")
}`

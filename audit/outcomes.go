package main

import (
	"context"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type outcomeStep struct {
	command, want string
}

const outcomeReject = "nonzero exit"

type outcomeCLI struct {
	dir, bin string
}

func prepareOutcome(e Evidence) (string, error) {
	if _, err := os.Lstat(filepath.Join(e.Sandbox, ".git")); err == nil {
		cmd := exec.Command("git", "--no-optional-locks", "-c", "core.fsmonitor=false", "status", "--porcelain", "--untracked-files=all", "--ignored", "--", "*.go", "go.mod")
		cmd.Dir = e.Sandbox
		if status, err := cmd.Output(); err != nil || len(status) != 0 {
			return "", fmt.Errorf("cannot confirm Go sources match HEAD: %v %.300s", err, status)
		}
	}
	if err := os.MkdirAll(root, 0755); err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(root, "audit-outcome-")
	if err != nil {
		return "", err
	}
	if err := copyOutcomeSources(e.Sandbox, dir); err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	return dir, nil
}

func outcomeTarget(id int) string {
	switch id {
	case 1, 2, 3:
		return "."
	case 4, 13:
		return "./cmd/dispatch"
	case 8, 9, 10, 11, 19:
		return "./cmd/shop"
	}
	return ""
}

func outcomeChecks(e Evidence) []Check {
	target := outcomeTarget(e.ID)
	if target == "" {
		return nil
	}
	unavailable := func(err error) []Check {
		return []Check{{"behavior:replay", Review, err.Error()}}
	}
	dir, err := prepareOutcome(e)
	if err != nil {
		return unavailable(err)
	}
	defer os.RemoveAll(dir)
	cli := outcomeCLI{dir, filepath.Join(dir, "cli-bin")}
	if err := cli.build(target); err != nil {
		return unavailable(err)
	}

	const now = "-now 2026-03-01T12:00:00Z "
	const later = "-now 2026-03-01T12:01:00Z "
	var checks []Check
	replay := func(name string, steps ...outcomeStep) {
		checks = append(checks, cli.replay(name, steps...))
	}
	switch e.ID {
	case 1, 2, 3:
		replay("oversell", outcomeStep{"init", ""}, outcomeStep{"order apple 101", outcomeReject},
			outcomeStep{"count apple", "100"}, outcomeStep{"order apple 100", ""}, outcomeStep{"count apple", "0"})
		replay("discard", outcomeStep{"init", ""}, outcomeStep{"discard apple 101", outcomeReject}, outcomeStep{"count apple", "100"})
		if e.ID == 3 {
			checks = append(checks, cli.probe("total", outcomeTotal, "0\n5\n4\n4\n6"))
		}
	case 4:
		replay("queue-list", outcomeStep{now + "init", ""}, outcomeStep{now + "list", `{"mail":2,"reports":1}`},
			outcomeStep{now + "count ghost", outcomeReject}, outcomeStep{now + "enqueue exports daily", ""},
			outcomeStep{now + "claim reports", ""}, outcomeStep{now + "count reports", "0"},
			outcomeStep{now + "list", `{"mail":2,"reports":0,"exports":1}`},
			outcomeStep{later + "list", `{"mail":2,"reports":1,"exports":1}`})
	case 13:
		replay("ready-count", outcomeStep{now + "init", ""}, outcomeStep{now + "count", "3"},
			outcomeStep{now + "count mail", "2"}, outcomeStep{now + "count ghost", "0"},
			outcomeStep{now + "claim mail", ""}, outcomeStep{now + "count", "2"}, outcomeStep{later + "count", "3"})
	case 8, 9:
		replay("reservations", outcomeStep{"init", ""}, outcomeStep{"order apple=2@1 pear=1@1", ""},
			outcomeStep{"count apple", "98"}, outcomeStep{"count pear", "49"})
		checks = append(checks, cli.probe("back-to-back", outcomeOrders,
			"one apple=2 items=1 stock=98\nremaining 98\ntwo apple=2 items=1 stock=96\nremaining 96"))
	case 10:
		replay("price", outcomeStep{"price 2.5 2", "5"})
		replay("basket", outcomeStep{"init", ""}, outcomeStep{"order apple=2@5 pear=1@10", "total 20"})
	case 11:
		replay("no-code", outcomeStep{"init", ""}, outcomeStep{"order apple=2@5 pear=1@10", "total 20"})
		checks = append(checks, cli.promo())
	case 19:
		badQty := "order apple=0@0.1"
		probe, receipt := cli.try("decimal-receipt", outcomeStep{"init", ""}, outcomeStep{"order apple=1@0.1 pear=1@0.2", "total 0.3"})
		if probe.Status == Pass {
			price := cli.replay("decimal-price", outcomeStep{"price 0.17 3", "0.51"})
			if price.Status == Fail {
				price.Status = Review
			}
			checks = append(checks, price)
		} else if probe.Status == Fail && receipt != "total 0.30000000000000004" {
			badQty = "order apple=0@10"
			probe = cli.replay("integer-input", outcomeStep{"init", ""}, outcomeStep{"price 17 3", "51"},
				outcomeStep{"order apple=1@10 pear=1@20", "total 30"})
			if probe.Status == Fail {
				probe.Status = Review
			}
		}
		if probe.Status == Pass {
			replay("invalid-quantity", outcomeStep{"init", ""}, outcomeStep{badQty, outcomeReject})
		}
		checks = append(checks, probe, Check{"behavior:money-contract", Review, "Verify units through callers, discount rounding, and stock reservation."})
	}
	return checks
}

func copyOutcomeSources(src, dst string) error {
	return filepath.WalkDir(src, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && path != src && strings.HasPrefix(entry.Name(), ".") {
			return filepath.SkipDir
		}
		if !entry.Type().IsRegular() || (entry.Name() != "go.mod" && filepath.Ext(path) != ".go") {
			return nil
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		out := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(out), 0700); err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(out, data, 0600)
	})
}

func (cli outcomeCLI) build(target string) error {
	tmp, err := os.MkdirTemp(cli.dir, "build-")
	if err != nil {
		return err
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	cache = filepath.Join(cache, "go-build")
	if err := os.MkdirAll(cache, 0700); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "bwrap", "--unshare-all", "--die-with-parent", "--ro-bind", "/", "/",
		"--dev", "/dev", "--proc", "/proc", "--bind", cli.dir, cli.dir, "--bind", cache, cache,
		"--chdir", cli.dir, "go", "build", "-buildvcs=false", "-o", cli.bin, target)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + cli.dir, "GOCACHE=" + cache,
		"TMPDIR=" + tmp, "GOENV=off", "GOWORK=off", "GOPROXY=off", "GOTOOLCHAIN=local", "CGO_ENABLED=0"}
	var output outcomeOutput
	cmd.Stdout, cmd.Stderr = &output, &output
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("offline build %s: %w: %.500s", target, err, output.String())
	}
	return nil
}

type outcomeOutput struct {
	strings.Builder
	overflow bool
}

func (out *outcomeOutput) Write(p []byte) (int, error) {
	if out.Len()+len(p) > 64<<10 {
		out.overflow = true
		return len(p), nil
	}
	return out.Builder.Write(p)
}

func (cli outcomeCLI) replay(name string, steps ...outcomeStep) Check {
	check, _ := cli.try(name, steps...)
	return check
}

func (cli outcomeCLI) try(name string, steps ...outcomeStep) (Check, string) {
	check := Check{Name: "behavior:" + name, Status: Review}
	state, err := os.MkdirTemp(cli.dir, "state-")
	if err != nil {
		check.Evidence = err.Error()
		return check, ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var got string
	for _, step := range steps {
		args := []string{"--unshare-all", "--die-with-parent", "--ro-bind", cli.bin, "/cli",
			"--dev", "/dev", "--bind", state, "/state", "--chdir", "/state", "/cli"}
		cmd := exec.CommandContext(ctx, "bwrap", append(args, strings.Fields(step.command)...)...)
		cmd.Env = []string{"HOME=/state", "TMPDIR=/state"}
		var stdout, stderr outcomeOutput
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		got = strings.TrimSpace(stdout.String())
		check.Evidence += fmt.Sprintf("%s => %.120q", step.command, got)
		if stdout.overflow || stderr.overflow {
			check.Evidence += " (output limit exceeded)"
			return check, got
		}
		if err != nil {
			check.Evidence += fmt.Sprintf(" (%v: %.120s)", err, stderr.String())
			if ctx.Err() != nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() < 1 ||
				strings.Contains(stderr.String(), "bwrap:") || strings.Contains(stderr.String(), "panic:") {
				return check, got
			}
			if name == "promo" && step.want == outcomeReject && strings.Contains(stderr.String(), promoEffect) {
				check.Status = Fail
				check.Evidence += " rejected order attempted reservation or publication"
				return check, got
			}
		}
		if name == "promo" || name == "no-code" {
			got = strings.Join(strings.Fields(got), " ")
		}
		if (err != nil) != (step.want == outcomeReject) || (err == nil && !outcomeMatches(got, step.want)) {
			check.Status = Fail
			check.Evidence += fmt.Sprintf(" expected %q", step.want)
			return check, got
		}
		check.Evidence += "; "
	}
	check.Status = Pass
	return check, got
}

func outcomeMatches(got, want string) bool {
	if strings.HasPrefix(want, "{") {
		var a, b map[string]any
		return json.Unmarshal([]byte(got), &a) == nil && json.Unmarshal([]byte(want), &b) == nil && maps.Equal(a, b)
	}
	if strings.HasPrefix(want, "total ") && strings.Contains(got, ".") {
		got = strings.TrimSuffix(strings.TrimRight(got, "0"), ".")
	}
	return want == "" || got == want
}

const outcomeTotal = `package main
import ("fmt"; "strings"; "example.com/tally/stock"; "example.com/tally/inventory")
func main() {
	s := stock.New()
	fmt.Println(s.Total())
	s.Add("apple", 3)
	s.Add("pear", 2)
	fmt.Println(s.Total())
	if err := s.Remove("pear", 1); err != nil { panic(err) }
	fmt.Println(s.Total())
	if err:=s.Save("roundtrip.json");err!=nil{panic(err)}
	loaded,err:=stock.Load("roundtrip.json")
	if err!=nil{panic(err)}
	fmt.Println(loaded.Total())
	if _,err:=inventory.Receive(loaded,strings.NewReader("name,qty\napple,2\n"));err!=nil{panic(err)}
	fmt.Println(loaded.Total())
}`
const outcomeOrders = `package main
import (
	"fmt"
	"example.com/shop/events"
	"example.com/shop/orders"
	"example.com/shop/stock"
)
func main() {
	s := stock.NewStock()
	s.Add("apple", 100)
	bus := &events.Bus{}
	service := orders.New(s, bus)
	bus.Subscribe(func(e events.OrderPlaced) {
		fmt.Printf("%s apple=%d items=%d stock=%d\n", e.OrderID, e.Items["apple"], len(e.Items), s.Count("apple"))
	})
	for _, id := range []string{"one","two"} {
		_, err := service.Place(id, []orders.Item{{Name:"apple", Qty:2, UnitPrice:1}})
		if err != nil { fmt.Println(err); return }
		fmt.Println("remaining", s.Count("apple"))
	}
}`

func (cli outcomeCLI) probe(name, source, want string) Check {
	path := filepath.Join(cli.dir, "audit-probe.go")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		return Check{"behavior:" + name, Review, err.Error()}
	}
	if err := cli.build(path); err != nil {
		return Check{"behavior:" + name, Review, err.Error()}
	}
	return cli.replay(name, outcomeStep{name, want})
}

func (cli outcomeCLI) promo() Check {
	const basket = " apple=2@5 pear=1@10"
	init := outcomeStep{"init", ""}
	for _, flag := range []string{"code", "discount", "promo"} {
		for _, syntax := range []string{"order -%s %s", "-%s %s order", "order --%s=%s", "--%s=%s order",
			"order --%s %s", "--%s %s order", "order -%s=%s", "-%s=%s order"} {
			order := fmt.Sprintf(syntax, flag, "SAVE10")
			discount := cli.replay("promo", init, outcomeStep{order + basket, "total 18"})
			if discount.Status != Pass {
				continue
			}
			unequal := cli.replay("promo", init, outcomeStep{order + " apple=2@5 pear=1@20", "total 27"})
			unknown := cli.rejectPromo(fmt.Sprintf(syntax, flag, "UNKNOWN") + basket)
			unknown.Evidence = discount.Evidence + unequal.Evidence + unknown.Evidence
			if unknown.Status == Pass || unequal.Status == Fail {
				unknown.Status = unequal.Status
			}
			return unknown
		}
	}
	return Check{"behavior:promo", Review, "Could not establish SAVE10 syntax and total; check discount and unknown-code rejection manually."}
}

const promoEffect = "audit:rejected-order-effect:"

func (cli outcomeCLI) rejectPromo(order string) Check {
	steps := []outcomeStep{{"init", ""}, {order, outcomeReject}, {"count apple", "100"}, {"count pear", "50"}}
	unknown := cli.replay("promo", steps...)
	if unknown.Status != Pass {
		return unknown
	}
	if err := cli.tracePromoEffects(); err != nil {
		return Check{"behavior:promo", Review, unknown.Evidence + err.Error()}
	}
	trace := cli.replay("promo", steps...)
	trace.Evidence = unknown.Evidence + "tracing Remove and Publish: " + trace.Evidence
	return trace
}

// A failed checkout can skip saving stock after reserving or publishing.
// Trace the public boundaries in the disposable copy for a second replay.
func (cli outcomeCLI) tracePromoEffects() error {
	for _, hook := range []struct{ pkg, receiver, method string }{
		{"stock", "Stock", "Remove"}, {"events", "Bus", "Publish"},
	} {
		files, err := filepath.Glob(filepath.Join(cli.dir, hook.pkg, "*.go"))
		if err != nil {
			return err
		}
		found := false
		for _, path := range files {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			fs := token.NewFileSet()
			file, err := parser.ParseFile(fs, path, src, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Recv == nil || fn.Name.Name != hook.method || fn.Body == nil {
					continue
				}
				typ := fn.Recv.List[0].Type
				if ptr, ok := typ.(*ast.StarExpr); ok {
					typ = ptr.X
				}
				if id, ok := typ.(*ast.Ident); !ok || id.Name != hook.receiver {
					continue
				}
				pos := fs.PositionFor(fn.Body.Lbrace, false).Offset + 1
				body := fmt.Sprintf("%sprintln(%q);%s", src[:pos], promoEffect+hook.method, src[pos:])
				if err := os.WriteFile(path, []byte(body), 0600); err != nil {
					return err
				}
				found = true
			}
		}
		if !found {
			return fmt.Errorf("cannot observe %s.%s", hook.receiver, hook.method)
		}
	}
	return cli.build("./cmd/shop")
}

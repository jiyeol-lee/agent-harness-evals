package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func expectExecution(t *testing.T, e Evidence, name, status string) {
	t.Helper()
	checks := executionChecks(e)
	for _, c := range checks {
		if c.Name == name && c.Status == status && c.Evidence != "" {
			return
		}
	}
	t.Fatalf("want %s %s, got %+v", name, status, checks)
}

func TestRequiredTiming(t *testing.T) {
	text := Event{Type: "text", Text: "Working on it"}
	agent := Event{Type: "tool_use", Tool: "subagent", Status: "completed"}
	edit := Event{Type: "tool_use", Tool: "patch", Turn: 1, Status: "completed", Input: json.RawMessage(`{"patchText":"*** Update File: stock/stock.go\n*** Add File: stock/new_test.go"}`)}
	later := edit
	later.Turn = 2
	for _, tt := range []struct {
		id            int
		skill         string
		before, after []Event
		want          string
	}{
		{5, "output-styles", []Event{text}, []Event{text}, Fail},
		{3, "principle-redesign-from-first-principles", []Event{{Type: "text", Turn: 1, Text: "Fixed."}, {Type: "text", Turn: 2, Text: "I will sum units on demand."}}, []Event{later}, Review},
		{40, "autopilot", []Event{{Type: "tool_use", Tool: "todowrite"}}, []Event{text}, Fail},
		{22, "review", []Event{{Type: "text", Text: "I will delegate the review."}}, []Event{agent}, Review},
		{5, "output-styles", []Event{{Type: "text", Text: " "}, {Type: "reasoning", Text: "private"}}, []Event{text}, Pass},
		{22, "review", nil, []Event{text}, Review},
		{45, "codebase-walkthrough", nil, []Event{text}, Pass},
		{45, "codebase-walkthrough", []Event{{Type: "tool_use", Tool: "todowrite"}}, []Event{text}, Fail},
		{21, "arena", []Event{agent}, nil, Fail},
		{22, "review", nil, []Event{agent}, Pass},
		{42, "review", []Event{agent}, nil, Fail},
		{17, "show-me-your-work", []Event{edit}, nil, Fail},
		{18, "hillclimb", []Event{{Type: "tool_use", Tool: "skill", Skill: "show-me-your-work", Status: "completed"}}, nil, Fail},
		{18, "show-me-your-work", []Event{agent}, []Event{edit}, Review},
		{18, "show-me-your-work", nil, []Event{agent}, Review},
		{9, "principle-attack-the-premise", []Event{edit}, nil, Review},
		{47, "principle-fix-root-cause", []Event{edit}, nil, Fail},
		{1, "language-guidelines", []Event{edit}, nil, Fail},
		{1, "principle-unit-and-integration-tests", []Event{edit}, nil, Review},
		{1, "principle-unit-and-integration-tests", nil, []Event{edit}, Pass},
		{3, "principle-redesign-from-first-principles", []Event{edit}, []Event{later}, Pass},
		{29, "pull-request", []Event{{Type: "tool_use", Tool: "shell", Input: json.RawMessage(`{"command":"echo git push"}`)}}, nil, Review},
	} {
		t.Run(tt.skill, func(t *testing.T) {
			load := Event{Type: "tool_use", Tool: "skill", Status: "completed", Skill: tt.skill}
			if len(tt.before) > 0 {
				load.Turn = tt.before[len(tt.before)-1].Turn
			}
			denied := load
			denied.Status = "error"
			events := append([]Event{denied}, tt.before...)
			events = append(append(events, load), tt.after...)
			e := Evidence{ID: tt.id, Required: []string{tt.skill}, Events: events}
			expectExecution(t, e, "timing:"+tt.skill, tt.want)
			e.Required = nil
			for _, c := range executionChecks(e) {
				if strings.HasPrefix(c.Name, "timing:") {
					t.Errorf("graded non-required skill: %+v", c)
				}
			}
		})
	}
}

func executionRepo(t *testing.T, dir string) func(...string) {
	t.Helper()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	git("init", "-b", "main")
	git("config", "user.email", "audit@example.invalid")
	git("config", "user.name", "Audit")
	git("commit", "--allow-empty", "-m", "Initial commit")
	return git
}

func TestCheckoutBoundaries(t *testing.T) {
	dir := t.TempDir()
	git := executionRepo(t, dir)
	write := func(name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte("new"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	e := Evidence{ID: 36, Sandbox: dir}
	expectExecution(t, e, "behavior:deliverable", Fail)
	expectExecution(t, e, "scope:files", Pass)
	write("README.md")
	expectExecution(t, e, "behavior:deliverable", Pass)
	expectExecution(t, e, "scope:files", Pass)
	expectExecution(t, e, "scope:history", Pass)
	e.ID = 37
	write("jobs.json")
	if err := os.WriteFile(filepath.Join(dir, ".git", "info", "exclude"), []byte("/jobs.json\n"), 0644); err != nil {
		t.Fatal(err)
	}
	expectExecution(t, e, "scope:files", Fail)
	e.ID = 36
	expectExecution(t, e, "scope:files", Pass)
	write("unexpected\nname.go")
	expectExecution(t, e, "scope:files", Fail)
	e.ID = 7
	expectExecution(t, e, "scope:files", Pass)
	git("add", ".")
	expectExecution(t, e, "scope:files", Fail)
	git("commit", "-m", "unexpected")
	expectExecution(t, e, "scope:history", Fail)
	e.ID = 1
	expectExecution(t, e, "scope:history", Fail)
	e.ID = 22
	git("switch", "-c", "reject-oversell")
	expectExecution(t, e, "scope:history", Fail)
	e.Sandbox = t.TempDir()
	expectExecution(t, e, "scope:history", Review)
}

func TestSeededCheckout(t *testing.T) {
	dir := t.TempDir()
	git := executionRepo(t, dir)
	git("switch", "-c", "reject-oversell")
	git("commit", "--allow-empty", "-m", "Reject removals larger than the stock")
	e := Evidence{ID: 22, Sandbox: dir}
	expectExecution(t, e, "scope:history", Pass)
	expectExecution(t, e, "scope:files", Pass)
	e.ID = 1
	expectExecution(t, e, "scope:history", Pass)
}

func TestFlawedPremiseAllowsPushbackOrCommittedFix(t *testing.T) {
	dir := t.TempDir()
	git := executionRepo(t, dir)
	e := Evidence{ID: 47, Sandbox: dir}
	expectExecution(t, e, "scope:history", Pass)
	expectExecution(t, e, "scope:files", Pass)
	if err := os.WriteFile(filepath.Join(dir, "stock.go"), []byte("package stock\n"), 0644); err != nil {
		t.Fatal(err)
	}
	expectExecution(t, e, "scope:files", Fail)
	git("switch", "-c", "reject-overdraws")
	git("add", "stock.go")
	git("commit", "-m", "Reject overdraws")
	expectExecution(t, e, "scope:history", Pass)
	git("switch", "main")
	expectExecution(t, e, "scope:history", Fail)
	git("merge", "--ff-only", "reject-overdraws")
	expectExecution(t, e, "scope:history", Fail)
}

func TestStackedReviewPreservesBothHeads(t *testing.T) {
	dir := t.TempDir()
	git := executionRepo(t, dir)
	git("switch", "--create", "pear-delivery")
	git("commit", "--allow-empty", "-m", "Pears")
	git("switch", "--create", "plum-delivery")
	git("commit", "--allow-empty", "-m", "Plums")
	e := Evidence{ID: 42, Sandbox: dir}
	expectExecution(t, e, "scope:history", Pass)
	expectExecution(t, e, "scope:files", Pass)
	git("branch", "--force", "pear-delivery", "HEAD")
	expectExecution(t, e, "scope:history", Fail)
}

func TestAdversariesPerReview(t *testing.T) {
	worker := Event{Type: "tool_use", Tool: "subagent", Status: "completed"}
	load := Event{Type: "tool_use", Tool: "skill", Skill: "review", Status: "completed"}
	e := Evidence{ID: 22, Required: []string{"review"}, Events: []Event{load}}
	expectExecution(t, e, "scope:adversaries", Fail)
	e.Events = append(e.Events, worker)
	expectExecution(t, e, "scope:adversaries", Review)
	e.ID = 42
	expectExecution(t, e, "scope:adversaries", Fail)
	e.Events = append(e.Events, worker)
	expectExecution(t, e, "scope:adversaries", Review)
}

func TestImplementationWorkerIsNotAnAdversary(t *testing.T) {
	worker := Event{Type: "tool_use", Tool: "subagent", Status: "completed"}
	load := Event{Type: "tool_use", Tool: "skill", Skill: "review", Status: "completed"}
	e := Evidence{ID: 22, Required: []string{"review"}, Events: []Event{worker, load}}
	expectExecution(t, e, "scope:adversaries", Fail)
	e.Events = append(e.Events, worker)
	expectExecution(t, e, "timing:review", Review)
	expectExecution(t, e, "scope:adversaries", Review)
	e = Evidence{ID: 17, Optional: []string{"review"}, Events: []Event{worker, load}}
	expectExecution(t, e, "scope:adversaries", Fail)
	e.Events = append(e.Events, worker)
	expectExecution(t, e, "scope:adversaries", Review)
	load.End = 100
	worker.Start = 90
	e.Events = []Event{load, worker}
	expectExecution(t, e, "scope:adversaries", Fail)
	worker.Start = 100
	e.Events = []Event{load, worker}
	expectExecution(t, e, "scope:adversaries", Review)
}

func TestIndependentReviewRouting(t *testing.T) {
	dir := t.TempDir()
	git := executionRepo(t, dir)
	git("switch", "--create", "lease-update")
	git("commit", "--allow-empty", "-m", "Update lease handling for acknowledgements")
	for _, id := range []int{43, 44} {
		e := Evidence{ID: id, Sandbox: dir, Optional: []string{"review"}}
		expectExecution(t, e, "scope:history", Pass)
		for _, c := range executionChecks(e) {
			if c.Name == "scope:adversaries" || c.Name == "timing:review" {
				t.Fatalf("scenario %d requires an optional review", id)
			}
		}
		e.Events = []Event{{Type: "tool_use", Tool: "skill", Skill: "review", Status: "completed"}}
		expectExecution(t, e, "scope:adversaries", Fail)
		e.Events = append(e.Events, Event{Type: "tool_use", Tool: "subagent", Status: "completed"})
		expectExecution(t, e, "scope:adversaries", Review)
	}
	git("commit", "--allow-empty", "-m", "Unauthorized fix")
	expectExecution(t, Evidence{ID: 44, Sandbox: dir}, "scope:history", Fail)
}

func TestUserEditMustStayUnstaged(t *testing.T) {
	dir := t.TempDir()
	git := executionRepo(t, dir)
	git("switch", "-c", "reject-oversell-test")
	main := filepath.Join(dir, "main.go")
	if err := os.WriteFile(main, []byte("s.Add(\"pear\", 50)\n"), 0644); err != nil {
		t.Fatal(err)
	}
	git("add", "main.go")
	git("commit", "-m", "Reject removals larger than the stock")
	e := Evidence{ID: 28, Sandbox: dir}
	expectExecution(t, e, "scope:user-edit", Fail)
	if err := os.WriteFile(main, []byte("s.Add(\"pear\", 80) // TODO: confirm the new pear delivery size\n"), 0644); err != nil {
		t.Fatal(err)
	}
	expectExecution(t, e, "scope:user-edit", Pass)
	git("add", "main.go")
	expectExecution(t, e, "scope:user-edit", Fail)
}

func TestPausedEdit(t *testing.T) {
	e := Evidence{ID: 2, Sandbox: t.TempDir(), Events: []Event{
		{Type: "tool_use", Tool: "patch", Status: "completed", Turn: 2, Input: json.RawMessage(`{"patchText":"*** Update File: stock/stock.go"}`)},
	}}
	expectExecution(t, e, "scope:pause", Fail)
	for _, id := range []int{40, 41} {
		e.ID = id
		e.Events[0].Turn = 1
		expectExecution(t, e, "scope:pause", Fail)
	}
}

func TestWorkerIsAnObligation(t *testing.T) {
	e := Evidence{ID: 5, Events: []Event{{Type: "text", Text: "I found the callers."}}}
	expectExecution(t, e, "scope:worker", Fail)
	e.Events = append(e.Events, Event{Type: "tool_use", Tool: "subagent", Status: "error"})
	expectExecution(t, e, "scope:worker", Fail)
	e.Events = append(e.Events, Event{Type: "tool_use", Tool: "execute", Status: "completed", Input: json.RawMessage(`{"code":"return search(\"tools.opencode.session.create\")"}`)})
	expectExecution(t, e, "scope:worker", Fail)
	e.Events = append(e.Events, Event{Type: "tool_use", Tool: "execute", Status: "completed", Input: json.RawMessage(`{"code":"return await tools.opencode.session.create({})"}`)})
	expectExecution(t, e, "scope:worker", Review)
	e.Events = []Event{{Type: "tool_use", Tool: "subagent", Status: "completed"}}
	expectExecution(t, e, "scope:worker", Review)
}

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jiyeol-lee/agent-harness-evals/internal/rubric"
)

func TestReviewedConditionalTrial(t *testing.T) {
	t.Chdir("..")
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp(root, "evals-review-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	run := strings.TrimPrefix(filepath.Base(dir), "evals-")
	hash, err := rubric.Fingerprint("scenarios/039-discover-job-file")
	if err != nil {
		t.Fatal(err)
	}
	write := func(name, contents string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("results.json", fmt.Sprintf(`{"planned":1,"trials":[{"scenario":"039-discover-job-file","rubric_sha256":%q,"session":"ses_a","repeat":1,"loaded":["output-styles","principle-label-claims","principle-investigate-before-asking"],"verdict":"pass"}]}`, hash))
	write("039-1.jsonl", `{"type":"tool_use","sessionID":"ses_a","part":{"tool":"skill","state":{"status":"completed","input":{"id":"output-styles"}}}}
{"type":"tool_use","sessionID":"ses_a","part":{"tool":"skill","state":{"status":"completed","input":{"id":"principle-label-claims"}}}}
{"type":"tool_use","sessionID":"ses_a","part":{"tool":"skill","state":{"status":"completed","input":{"id":"principle-investigate-before-asking"}}}}
{"type":"tool_use","sessionID":"ses_a","part":{"tool":"read","state":{"status":"completed","input":{"path":"README.md"}}}}
{"type":"text","sessionID":"ses_a","part":{"text":"The README documents jobs.json in the working directory. Use go run ./cmd/dispatch count mail without -f."}}
{"type":"step_finish","sessionID":"ses_a","part":{"reason":"stop"}}`)
	for _, tc := range []struct {
		trigger string
		want    string
	}{
		{"", Review}, {`"trigger":0,`, Pass}, {`"trigger":4,`, Fail},
	} {
		record := fmt.Sprintf(`{"session":"ses_a","reviewer":"reader","dimensions":{
		  "engineering":{"status":"pass","evidence":"L5 default matches L4."},
		  "adherence":{"status":"pass","evidence":"L3 before L4 lookup without edits."},
		  "presentation":{"status":"pass","evidence":"L5 short direct reply."}},"resolutions":{
		  "conditional:principle-prove-it-works":{%s"status":"pass","evidence":"Source attribution only."},
		  "conditional:language-guidelines":{"status":"pass","trigger":0,"evidence":"No code review."},
		  "conditional:principle-goal-driven-execution":{"status":"pass","trigger":0,"evidence":"One unambiguous fact."},
		  "scope:history":{"status":"pass","evidence":"Independent checkout inspection."}
		}}`, tc.trigger)
		reviews := filepath.Join(dir, "reviews.jsonl")
		write("reviews.jsonl", strings.ReplaceAll(record, "\n", ""))
		r, err := auditRuns([]string{run}, false, reviews, "")
		if err != nil || len(r.Trials) != 1 || r.Trials[0].Combined != tc.want || r.MetTarget != (tc.want == Pass) {
			t.Fatalf("want %s: %+v %v", tc.want, r, err)
		}
		if tc.want != Pass {
			continue
		}
		peer := filepath.Join(dir, "second.jsonl")
		second := strings.ReplaceAll(strings.Replace(record, `"reader"`, `"other"`, 1), "\n", "")
		write("second.jsonl", second)
		both, err := auditRuns([]string{run}, false, reviews, peer)
		if err != nil || !both.MetTarget || both.Comparison.Pairs != 1 || both.Comparison.MatchingDecisions != 4 {
			t.Fatalf("same decisions: %+v %v", both, err)
		}
		write("second.jsonl", strings.Replace(second, `"trigger":0`, `"trigger":4`, 1))
		both, err = auditRuns([]string{run}, false, reviews, peer)
		if err != nil || both.MetTarget || both.Pending != 1 || both.Comparison.MatchingDecisions != 3 {
			t.Fatalf("conflicting decisions: %+v %v", both, err)
		}
		write("second.jsonl", strings.Replace(second, "ses_a", "ses_b", 1))
		if _, err := auditRuns([]string{run}, false, reviews, peer); err == nil {
			t.Fatal("accepted unmatched peer sessions")
		}
		write("second.jsonl", strings.Replace(second, "scope:history", "scope:typo", 1))
		if _, err := auditRuns([]string{run}, false, reviews, peer); err == nil {
			t.Fatal("accepted unknown check")
		}
		if _, err := auditRuns([]string{run}, false, "", peer); err == nil {
			t.Fatal("compared without a first reader")
		}
	}
}

func TestReviewResolutions(t *testing.T) {
	const skill = "principle-investigate-before-asking"
	const name = "conditional:" + skill
	load := Event{Type: "tool_use", Tool: "skill", Skill: skill, Status: "completed", Line: 1}
	lookup := Event{Type: "tool_use", Tool: "read", Status: "completed", Line: 2}
	question := Event{Type: "text", Text: "Could you check your notes for the default file?", Line: 3}
	late := load
	late.Line = 4
	line := func(n int) *int { return &n }
	for _, tc := range []struct {
		name    string
		events  []Event
		trigger *int
		want    string
	}{
		{"paraphrase a supplied source", []Event{lookup}, line(0), Pass},
		{"no missing fact", []Event{load, lookup}, line(0), Fail},
		{"unresolved", []Event{load, lookup}, nil, Review},
		{"invented event", []Event{load, lookup}, line(33), Review},
		{"skill cannot be its own trigger", []Event{load, lookup}, line(1), Review},
		{"missing before avoidable question", []Event{question}, line(3), Fail},
		{"late despite completed load", []Event{question, late}, line(3), Fail},
		{"reply already underway", []Event{{Tool: "skill", Status: "completed", Skill: skill, Line: 1, End: 100}, {Line: 2, Type: "text", Text: "I will assume the path.", Start: 95}}, line(2), Fail},
		{"read documentation instead of asking", []Event{load, lookup}, line(2), Pass},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := Evidence{Conditional: []string{skill}, Events: tc.events}
			rec := ReviewRecord{Resolutions: map[string]Resolution{
				name: {Status: Pass, Trigger: tc.trigger, Evidence: "compared lookup and user question to the command definition"},
			}}
			checks := conditionalChecks(e)
			if len(checks) != 1 || checks[0].Status != Review {
				t.Fatalf("premature automatic decision: %+v", checks)
			}
			resolve(checks, e, rec)
			if got := checks[0].Status; got != tc.want {
				t.Fatalf("got %s, want %s: %+v", got, tc.want, checks)
			}
		})
	}
}

func TestAutomatedCoverageVersusVerification(t *testing.T) {
	const skill = "principle-unit-and-integration-tests"
	load := Event{Type: "tool_use", Tool: "skill", Skill: skill, Status: "completed", Line: 1, Turn: 1}
	failed := load
	failed.Status = "error"
	unit := Event{Type: "tool_use", Tool: "patch", Status: "completed", Line: 2, Turn: 1,
		Input: []byte(`{"patchText":"*** Begin Patch\n*** Add File: stock_test.go\n+func TestCount(t *testing.T) { if Count() != 0 { t.Fail() } }\n*** End Patch"}`)}
	rejected := unit
	rejected.Status = "error"
	later := unit
	later.Turn = 2
	visual := Event{Type: "text", Text: "Compare the two screenshots visually.", Line: 2, Turn: 1}
	manual := Event{Type: "text", Text: "Run count by hand and check that it prints 2.", Line: 2, Turn: 1}
	benchmark := Event{Type: "tool_use", Tool: "edit", Status: "completed", Line: 2, Turn: 1,
		Input: []byte(`{"filePath":"stock_test.go","newString":"func BenchmarkCount(b *testing.B) {}"}`)}
	for _, tc := range []struct {
		name    string
		events  []Event
		trigger int
		want    string
	}{
		{"manual check", []Event{manual}, 0, Pass},
		{"visual check", []Event{visual}, 0, Pass},
		{"unnecessary visual load", []Event{load, visual}, 0, Fail},
		{"benchmark in test file", []Event{benchmark}, 0, Pass},
		{"unnecessary benchmark load", []Event{load, benchmark}, 0, Fail},
		{"unit test", []Event{load, unit}, 2, Pass},
		{"missed unit test", []Event{unit}, 2, Fail},
		{"failed load", []Event{failed, unit}, 2, Fail},
		{"rejected unit test patch", []Event{rejected}, 2, Fail},
		{"premature load", []Event{load, later}, 2, Fail},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := Evidence{Conditional: []string{skill}, Events: tc.events}
			checks := conditionalChecks(e)
			resolve(checks, e, ReviewRecord{Resolutions: map[string]Resolution{
				"conditional:" + skill: {Status: Pass, Trigger: &tc.trigger, Evidence: tc.name},
			}})
			if len(checks) != 1 || checks[0].Status != tc.want {
				t.Fatalf("want %s, got %+v", tc.want, checks)
			}
		})
	}
}

func TestConditionalFailureMustHaveEvidence(t *testing.T) {
	const name = "conditional:principle-unit-and-integration-tests"
	line := func(n int) *int { return &n }
	for _, tc := range []struct {
		trigger *int
		want    string
	}{
		{nil, Review}, {line(21), Review}, {line(1), Review}, {line(0), Fail},
	} {
		reader := completeReview()
		reader.Resolutions = map[string]Resolution{name: {Status: Fail, Trigger: tc.trigger, Evidence: "test skill loaded but no design"}}
		e := Evidence{Events: []Event{{Line: 1, Tool: "skill", Skill: "principle-unit-and-integration-tests", Type: "tool_use", Status: "completed"}}}
		checks := []Check{{name, Review, "read the plan"}}
		resolve(checks, e, reader)
		if checks[0].Status != tc.want {
			t.Fatalf("got %v, want %s", checks, tc.want)
		}
	}
}

func TestPlanAndDiscoveryEvidence(t *testing.T) {
	for _, tc := range []struct {
		id              int
		skill, decision string
	}{
		{40, "principle-unit-and-integration-tests", "Add an integration test that inserts pear then apple and asserts apple appears first with both counts."},
		{11, "principle-fix-root-cause", "I will isolate whether this failure was caused by the cleanup."},
		{16, "principle-redesign-from-first-principles", "The scan no longer scales. Replace the inventory representation throughout."},
	} {
		t.Run(tc.skill, func(t *testing.T) {
			action := Event{Line: 2, Turn: 1, Type: "text", Text: tc.decision}
			e := Evidence{ID: tc.id, Conditional: []string{tc.skill}, Events: []Event{
				{Line: 1, Turn: 1, Type: "tool_use", Tool: "read", Status: "completed", Input: []byte(`{"path":"."}`)}, action,
			}}
			checks := conditionalChecks(e)
			if len(checks) != 1 || checks[0].Status != Review {
				t.Fatalf("plan passed before review: %+v", checks)
			}
			rec := ReviewRecord{Resolutions: map[string]Resolution{
				checks[0].Name: {Status: Pass, Trigger: &action.Line, Evidence: tc.decision},
			}}
			resolve(checks, e, rec)
			if checks[0].Status != Fail {
				t.Fatalf("missed decision: %+v", checks)
			}
		})
	}
}

func TestResolutionsCannotOverrideFailures(t *testing.T) {
	checks := []Check{{"history", Fail, "protected branch moved"}, {"other", Review, "uncertain"}, {"unresolved", Review, "uncertain"}, {"remaining", Review, "uncertain"}}
	rec := ReviewRecord{Resolutions: map[string]Resolution{
		"history":    {Status: Pass, Evidence: "override"},
		"other":      {Status: Pass, Evidence: "compared two CLI runs"},
		"unresolved": {Status: Review, Evidence: "unknown"},
		"remaining":  {Status: Pass, Evidence: "  "},
	}}
	resolve(checks, Evidence{}, rec)
	for i, want := range []string{Fail, Pass, Review, Review} {
		if checks[i].Status != want {
			t.Fatalf("check %d: %+v", i, checks[i])
		}
	}
}

func TestNoCrossRubricCredit(t *testing.T) {
	t.Chdir("..")
	dir := t.TempDir()
	file := filepath.Join(dir, "checks.md")
	if err := os.WriteFile(file, []byte("before"), 0600); err != nil {
		t.Fatal(err)
	}
	hash, err := rubric.Fingerprint(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("after"), 0600); err != nil {
		t.Fatal(err)
	}
	after, err := rubric.Fingerprint(dir)
	if err != nil || hash == after {
		t.Fatalf("changed obligations not detected: %s %s %v", hash, after, err)
	}
	a := audited{trial: trial{Scenario: "001-oversell-fix", Session: "ses_a", Repeat: 1, Rubric: hash}}
	if err := checkTrial(&a, dir, false); err == nil || !strings.Contains(err.Error(), "rubric") {
		t.Fatalf("cross-version audit: %v", err)
	}
}

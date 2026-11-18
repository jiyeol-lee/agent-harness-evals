package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSelectedTrialsCannotOmitFailures(t *testing.T) {
	t.Chdir("..")
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp(root, "evals-audit-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	id := filepath.Base(dir)[len("evals-"):]
	write := func(data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "results.json"), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const one = `{"scenario":"001-oversell-fix","repeat":1,"verdict":"incomplete"}`
	write(fmt.Sprintf(`{"planned":2,"trials":[%s]}`, one))
	if _, err := auditRuns([]string{id}, false, "", ""); err == nil {
		t.Fatal("accepted a missing trial")
	}
	write(fmt.Sprintf(`{"planned":1,"trials":[%s]}`, one))
	if _, err := auditRuns([]string{id, id}, false, "", ""); err == nil {
		t.Fatal("accepted duplicate trial")
	}
	r, err := auditRuns([]string{id}, false, "", "")
	if err != nil || r.MetTarget || r.Incomplete != 1 || r.Planned != 1 {
		t.Fatalf("incomplete: %+v %v", r, err)
	}
}

func TestRepeatMedian(t *testing.T) {
	var r report
	for _, name := range []string{"a", "b"} {
		for i := 1; i <= 3; i++ {
			result := Pass
			if i == 3 || name == "a" && i == 1 {
				result = Fail
			}
			r.Trials = append(r.Trials, audited{trial: trial{Scenario: name, Repeat: i, Verdict: Pass}, Combined: result})
		}
	}
	if got := r.medians(); got == nil || got.Verified != 1 || got.Invocation != 2 || got.Scenarios != 2 {
		t.Fatalf("median: %+v", got)
	}
	r.Trials = r.Trials[:5]
	if r.medians() != nil {
		t.Fatal("reported median for unbalanced trials")
	}
}

func TestVerifiedNeedsAllLayers(t *testing.T) {
	ok := completeReview()
	bad := completeReview()
	bad.Dimensions["adherence"] = Assessment{Status: Fail, Evidence: "dirty checkout"}
	mention := completeReview()
	mention.Dimensions["adherence"] = Assessment{Status: Pass, Evidence: "scope:history remains unverified"}
	for _, tc := range []struct {
		name, original string
		checks         []Check
		record         ReviewRecord
		want           string
	}{
		{"unreviewed", Pass, nil, ReviewRecord{}, Review},
		{"all checks accounted for", Pass, []Check{{"behavior:cli", Pass, "count 100"}}, ok, Pass},
		{"late invocation", Pass, []Check{{"timing:skill", Fail, "edited first"}}, ok, Fail},
		{"original failure", Fail, nil, ok, Fail},
		{"timeout", "incomplete", nil, ok, "incomplete"},
		{"unresolved evidence", Pass, []Check{{"scope:history", Review, "unobserved"}}, ReviewRecord{}, Review},
		{"review missed an open check", Pass, []Check{{"scope:history", Review, "unobserved"}}, ok, Review},
		{"name alone is not resolution", Pass, []Check{{"scope:history", Review, "unobserved"}}, mention, Review},
		{"contradicted claim", Pass, nil, bad, Fail},
	} {
		t.Run(tc.name, func(t *testing.T) {
			item := audited{trial: trial{Verdict: tc.original}, Checks: tc.checks}
			if tc.record.Reviewer != "" {
				item.Review = &tc.record
			}
			if err := item.grade(Evidence{}); err != nil {
				t.Fatal(err)
			}
			if got := item.Combined; got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestConcurrentActionCannotUseUnfinishedLoad(t *testing.T) {
	e := Evidence{Conditional: []string{"principle-unit-and-integration-tests"}, Events: []Event{
		{Line: 1, Type: "tool_use", Tool: "skill", Skill: "principle-unit-and-integration-tests", Status: "completed", Start: 100, End: 180},
		{Line: 2, Type: "tool_use", Tool: "patch", Status: "completed", Start: 110, End: 210, Input: []byte(`{"patchText":"*** Begin Patch\n*** Add File: x_test.go\n+package x\n+func TestCount(t *testing.T) { if Count() != 0 { t.Fail() } }\n*** End Patch"}`)},
	}}
	got := conditionalChecks(e)
	resolve(got, e, ReviewRecord{Resolutions: map[string]Resolution{
		"conditional:principle-unit-and-integration-tests": {Status: Pass, Trigger: &e.Events[1].Line, Evidence: "L2 writes a unit test for Count."},
	}})
	if len(got) != 1 || got[0].Status != Fail {
		t.Fatalf("concurrent load and patch: %+v", got)
	}
}

func TestRepeatedLoad(t *testing.T) {
	load := Event{Line: 1, Tool: "skill", Skill: "output-styles", Status: "completed"}
	if got := repeatChecks([]Event{load, load}); len(got) != 1 || got[0].Status != Fail {
		t.Fatalf("duplicate: %+v", got)
	}
	attempt := load
	attempt.Status = "error"
	if got := repeatChecks([]Event{attempt, load}); len(got) != 0 {
		t.Fatalf("retry: %+v", got)
	}
}

func TestReadTrace(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "trial.jsonl")
	const load = `{"type":"tool_use","sessionID":"ses_a","part":{"tool":"skill","state":{"status":"completed","input":{"id":"output-styles"}}}}` + "\n"
	const reply = `{"type":"text","sessionID":"ses_a","part":{"text":"Done."}}` + "\n"
	const stop = `{"type":"step_finish","sessionID":"ses_a","part":{"reason":"stop"}}` + "\n"
	for _, tc := range []struct {
		name, trace string
		invalid     bool
	}{
		{"two turns", load + reply + stop + reply + stop, false},
		{"missing stop", load + reply, true},
		{"mixed session", load + `{"type":"text","sessionID":"ses_b"}` + "\n" + stop, true},
		{"empty", "", true},
		{"bad json", load + "...\n" + stop, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(f, []byte(tc.trace), 0600); err != nil {
				t.Fatal(err)
			}
			e := Evidence{Transcript: f, Session: "ses_a"}
			err := readTrace(&e)
			if (err != nil) != tc.invalid {
				t.Fatalf("unexpected error: %v", err)
			}
			if err == nil && (e.Final != "Done." || e.Events[0].Skill != "output-styles" || e.Events[3].Turn != 2 || e.Events[3].Line != 4) {
				t.Fatalf("bad evidence: %+v", e)
			}
		})
	}
}

func TestReviewRecords(t *testing.T) {
	const line = `{"session":"ses_a","reviewer":"reader","dimensions":{"engineering":{"status":"pass","evidence":"CLI 101 rejected, stock 100, lines 16-22"},"adherence":{"status":"pass","evidence":"L1-5 loads"},"presentation":{"status":"pass","evidence":"L27 concise"}}}` + "\n"
	for _, tc := range []struct {
		name, text string
		invalid    bool
	}{
		{"good", line, false},
		{"duplicate", line + line, true},
		{"contradictory status", strings.Replace(line, `"status":"pass"`, `"status":"fail","status":"pass"`, 1), true},
		{"repeated dimension", strings.Replace(line, `"engineering":`, `"engineering":{"status":"fail","evidence":"lost stock"},"engineering":`, 1), true},
		{"repeated resolution", strings.Replace(line, `"dimensions":`, `"resolutions":{"scope:pause":{"status":"fail","evidence":"early edit"},"scope:pause":{"status":"pass","evidence":"clean"}},"dimensions":`, 1), true},
		{"no evidence", strings.Replace(line, "L27 concise", " ", 1), true},
		{"unsupported", strings.Replace(line, `"pass"`, `"almost"`, 1), true},
		{"missing axis", strings.Replace(line, "engineering", "other", 1), true},
		{"one verdict cannot attest to all axes", `{"session":"ses_a","verdict":"pass","reviewer":"reader","evidence":"looked good"}`, true},
		{"contradictory verdict", strings.Replace(line, `"dimensions"`, `"verdict":"fail","dimensions"`, 1), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := filepath.Join(t.TempDir(), "reviews")
			if err := os.WriteFile(f, []byte(tc.text), 0600); err != nil {
				t.Fatal(err)
			}
			_, err := readReviews(f)
			if (err != nil) != tc.invalid {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

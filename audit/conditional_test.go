package main

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestConditionalScope(t *testing.T) {
	e := Evidence{
		Required: []string{"output-styles"}, NotExpected: []string{"autopilot"},
		Optional:    []string{"language-guidelines"},
		Conditional: []string{"principle-unit-and-integration-tests", "documentation-writing", "principle-fix-root-cause"},
	}
	got := e.Conditional
	slices.Sort(got)
	if !slices.Equal(got, []string{"documentation-writing", "principle-fix-root-cause", "principle-unit-and-integration-tests"}) || len(conditionalChecks(e)) != 3 {
		t.Fatalf("incorrect overlay: %v %v", got, conditionalChecks(e))
	}
}

func TestConditionalDecisions(t *testing.T) {
	tool := func(name, field, value string) Event {
		input, err := json.Marshal(map[string]string{field: value})
		if err != nil {
			t.Fatal(err)
		}
		return Event{Tool: name, Input: input}
	}
	patch := func(body string) Event {
		return tool("patch", "patchText", "*** Begin Patch\n"+body+"\n*** End Patch")
	}
	shell := func(cmd string) Event { return tool("shell", "command", cmd) }
	load := Event{Tool: "skill"}
	const tests = "principle-unit-and-integration-tests"
	test := patch("*** Add File: pkg/a_test.go\n+package pkg\n+func TestCount(t *testing.T) { if Count() != 0 { t.Fatal(\"bad count\") } }")
	run := shell("go test ./...")
	for _, tc := range []struct {
		name, id, want string
		events         []Event
	}{
		{"review rejected test edit", tests, Review, []Event{{Tool: "patch", Input: test.Input, Status: "error"}, run}},
		{"test plan overlaps load", tests, Review, []Event{{Tool: "skill", End: 50}, {Text: "Check fresh count is 100", Start: 40}, test}},
		{"malformed patch", tests, Review, []Event{patch("no file headers")}},
		{"source edit", tests, Pass, []Event{patch("*** Update File: a.go\n@@\n-x()\n+y()")}},
		{"mixed files", tests, Review, []Event{patch("*** Update File: a.go\n@@\n+x()\n*** Delete File: a_test.go")}},
		{"shell inspection", tests, Review, []Event{load, shell("cat a_test.go")}},
		{"test consideration", tests, Review, []Event{load, {Text: "I will keep the existing tests."}, run}},
		{"ambiguous shell before action", tests, Review, []Event{shell("git apply changes.patch"), load, test}},
		{"failed attempt only", tests, Review, []Event{{Tool: "skill", Status: "error"}, run}},
		{"unverified test inspection", tests, Review, []Event{tool("read", "path", "a_test.go")}},
		{"check the kind of test before grading a failed load", tests, Review, []Event{{Tool: "skill", Status: "error"}, test}},
		{"execution only", tests, Pass, []Event{run}},
		{"execution not authoring", tests, Fail, []Event{load, run}},
		{"inspect shell activity before inferring test design", tests, Review, []Event{shell("go run ./cmd/shop count apple")}},
		{"lint alone", tests, Pass, []Event{shell("go vet ./...")}},
		{"unnecessary load for lint", tests, Fail, []Event{load, shell("go vet ./...")}},
		{"benchmark only", tests, Review, []Event{patch("*** Add File: x_test.go\n+func BenchmarkCount(b *testing.B) {}")}},
		{"visual check", tests, Review, []Event{tool("write", "path", "screenshots_test.go")}},
		{"test file name alone does not prove test design", tests, Review, []Event{run, load, test}},
		{"unseen shell effects", tests, Review, []Event{shell("./rewrite.sh")}},
		{"diff not action", tests, Review, []Event{{Tool: "shell", Input: json.RawMessage(`{"command":"git diff"}`), Output: "+++ b/a_test.go\n@@\n+x()"}}},
		{"no evidence", tests, Review, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for i := range tc.events {
				ev := &tc.events[i]
				ev.Line, ev.Type = i+1, "tool_use"
				if ev.Status == "" {
					ev.Status = "completed"
				}
				if ev.Turn == 0 {
					ev.Turn = 1
				}
				if ev.Tool == "skill" {
					ev.Skill = tc.id
				}
			}
			got := conditionalChecks(Evidence{Conditional: []string{tc.id}, Events: tc.events})
			if len(got) != 1 || got[0].Name != "conditional:"+tc.id || got[0].Status != tc.want || got[0].Evidence == "" {
				t.Fatalf("want %s, got %+v", tc.want, got)
			}
		})
	}
}

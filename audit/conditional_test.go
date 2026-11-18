package main

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestConditionalScope(t *testing.T) {
	e := Evidence{
		Required: []string{"worktree"}, NotExpected: []string{"orchestrate"},
		Optional:    []string{"language-guidelines"},
		Conditional: []string{"principle-unit-and-integration-tests", "principle-comment-only-when-necessary", "principle-fix-root-cause"},
	}
	got := e.Conditional
	slices.Sort(got)
	if !slices.Equal(got, []string{"principle-comment-only-when-necessary", "principle-fix-root-cause", "principle-unit-and-integration-tests"}) || len(conditionalChecks(e)) != 3 {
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
	comments, tests := "principle-comment-only-when-necessary", "principle-unit-and-integration-tests"
	edit := patch("*** Update File: a.go\n@@\n-// old\n-x()")
	test := patch("*** Add File: pkg/a_test.go\n+package pkg\n+func TestCount(t *testing.T) { if Count() != 0 { t.Fatal(\"bad count\") } }")
	run := shell("go test ./...")
	for _, tc := range []struct {
		name, id, want string
		events         []Event
	}{
		{"deleted comment", comments, Fail, []Event{edit}},
		{"writing a rejected patch", comments, Pass, []Event{load, {Tool: "patch", Input: edit.Input, Status: "error"}, run}},
		{"review rejected test edit", tests, Review, []Event{{Tool: "patch", Input: test.Input, Status: "error"}, run}},
		{"failed task dispatch", "orchestrate", Fail, []Event{{Tool: "task", Status: "error"}, run}},
		{"test plan overlaps load", tests, Review, []Event{{Tool: "skill", End: 50}, {Text: "Check fresh count is 100", Start: 40}, test}},
		{"edited block interior", comments, Fail, []Event{patch("*** Update File: a.go\n@@\n /*\n-old\n+new\n */")}},
		{"inline", comments, Fail, []Event{patch("*** Add File: a.go\n+x() // reason")}},
		{"same trailing comment", comments, Pass, []Event{patch("*** Update File: a.go\n@@\n-x() // same\n+y() // same")}},
		{"same edit context", comments, Pass, []Event{{Tool: "edit", Input: json.RawMessage(`{"filePath":"a.go","oldString":"// same\nx()","newString":"// same\ny()"}`)}}},
		{"edited out", comments, Fail, []Event{{Tool: "edit", Input: json.RawMessage(`{"filePath":"a.go","oldString":"// remove\nx()","newString":"x()"}`)}}},
		{"malformed patch", comments, Review, []Event{patch("no file headers")}},
		{"unverified workdir", "worktree", Review, []Event{{Tool: "shell", Input: json.RawMessage(`{"workdir":"/path/worktree/r/feature","command":"git status"}`)}}},
		{"literals and context", comments, Pass, []Event{patch("*** Update File: a.go\n@@\n // context\n-x := \"https://foo\"\n+x := `/* text */`")}},
		{"non code", comments, Pass, []Event{patch("*** Add File: notes.md\n+// example")}},
		{"whole file deleted", comments, Review, []Event{patch("*** Delete File: a.go")}},
		{"mixed files", comments, Fail, []Event{patch("*** Add File: x.go\n+// new\n*** Delete File: a.go")}},
		{"physical lines", comments, Fail, []Event{patch("*** Update File: x.go\n@@\n //line generated.go:100\n+// new")}},
		{"prior inspection", comments, Pass, []Event{tool("read", "path", "a.go"), load, edit}},
		{"shell inspection", comments, Review, []Event{load, shell("cat a.go")}},
		{"test consideration", tests, Review, []Event{load, {Text: "I will keep the existing tests."}, run}},
		{"ambiguous shell before action", tests, Review, []Event{shell("git apply changes.patch"), load, test}},
		{"failed attempt only", tests, Review, []Event{{Tool: "skill", Status: "error"}, run}},
		{"code mode delegation", "orchestrate", Fail, []Event{tool("execute", "code", "return await tools.opencode.session.spawn({})")}},
		{"code mode tool discovery", "worktree", Pass, []Event{tool("execute", "code", `return search("tools.opencode.worktree_create")`)}},
		{"unauditable write", comments, Review, []Event{{Tool: "write", Input: json.RawMessage(`{"filePath":"file.go","content":"package p"}`)}}},
		{"possible review", comments, Review, []Event{load, tool("read", "path", "a.go")}},
		{"unverified read-only review", comments, Review, []Event{tool("read", "path", "a.go")}},
		{"in time", comments, Pass, []Event{load, edit}},
		{"too late", comments, Fail, []Event{edit, load}},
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
		{"worktree wrapper", "worktree", Fail, []Event{shell("go run ~/.config/opencode/scripts/worktree/main.go list")}},
		{"git worktree", "worktree", Fail, []Event{shell("git worktree add ../other")}},
		{"unneeded worktree", "worktree", Fail, []Event{load, run}},
		{"delegation", "orchestrate", Fail, []Event{{Tool: "task"}}},
		{"failed dispatch also needs preparation", "orchestrate", Fail, []Event{{Tool: "subagent", Status: "error"}}},
		{"a test run alone does not establish a missing fact", "principle-investigate-before-asking", Review, []Event{load, run}},
		{"documentation can answer a missing fact", "principle-investigate-before-asking", Review, []Event{load, tool("read", "path", "README.md")}},
		{"missing load depends on the question", "principle-investigate-before-asking", Review, []Event{run}},
		{"decision without worker", "orchestrate", Review, []Event{load, run}},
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

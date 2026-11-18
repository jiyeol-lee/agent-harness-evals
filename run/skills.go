package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

var inventory = strings.Fields(`
arena authoring-skills autopilot documentation-writing hillclimb
in-your-own-words interrogate language-guidelines orchestrate output-styles
principle-attack-the-premise principle-comment-only-when-necessary principle-fix-root-cause
principle-goal-driven-execution principle-investigate-before-asking principle-label-claims
principle-prove-it-works principle-redesign-from-first-principles
principle-simplicity-first principle-unit-and-integration-tests pull-request
reflect show-me-your-work technical-design worktree
`)

type expectations struct {
	Required    []string `json:"required"`
	Conditional []string `json:"conditional"`
	Optional    []string `json:"optional"`
	NotExpected []string `json:"not_expected"`
}

func checkInventory(root string, names []string) error {
	files, err := filepath.Glob(filepath.Join(root, "*", "SKILL.md"))
	if err != nil {
		return err
	}
	var installed, extra, missing []string
	for _, file := range files {
		name := filepath.Base(filepath.Dir(file))
		installed = append(installed, name)
		if !slices.Contains(names, name) {
			extra = append(extra, name)
		}
	}
	for _, name := range names {
		if !slices.Contains(installed, name) {
			missing = append(missing, name)
		}
	}
	if len(extra)+len(missing) > 0 {
		return fmt.Errorf("skill inventory differs at %s: unclassified %v, not installed %v", root, extra, missing)
	}
	return nil
}

func (e expectations) validate(names []string) error {
	seen := map[string]bool{}
	for _, group := range [][]string{e.Required, e.Conditional, e.Optional, e.NotExpected} {
		for _, name := range group {
			if !slices.Contains(names, name) {
				return fmt.Errorf("unknown skill %q", name)
			}
			if seen[name] {
				return fmt.Errorf("duplicate skill %q", name)
			}
			seen[name] = true
		}
	}
	for _, name := range names {
		if !seen[name] {
			return fmt.Errorf("unclassified skill %q", name)
		}
	}
	return nil
}

func (r *result) recordTurn(data []byte) error {
	r.turn++
	stopped := false
	for line := range bytes.Lines(data) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var event struct {
			Type, SessionID string
			Part            struct {
				Tool, Reason string
				State        struct {
					Status string
					Input  json.RawMessage
				}
			}
		}
		if err := json.Unmarshal(line, &event); err != nil {
			return err
		}
		if event.SessionID == "" {
			return errors.New("missing session ID")
		}
		if r.session == "" {
			r.session = event.SessionID
		}
		if r.session != event.SessionID {
			return errors.New("session changed")
		}
		if event.Type == "error" {
			return errors.New("OpenCode error, see transcript")
		}
		stopped = event.Type == "step_finish" && event.Part.Reason == "stop"
		if event.Type != "tool_use" {
			continue
		}
		switch event.Part.Tool {
		case "subagent":
			r.subagent++
		case "skill":
			var input struct{ ID string }
			if err := json.Unmarshal(event.Part.State.Input, &input); err != nil || input.ID == "" {
				return errors.New("skill call without ID")
			}
			if !slices.Contains(r.attempts, input.ID) {
				r.attempts = append(r.attempts, input.ID)
			}
			if event.Part.State.Status == "completed" && !slices.Contains(r.skills, input.ID) {
				if want := r.sc.firstLoad[input.ID]; want != 0 && want != r.turn {
					r.wrongTurn = append(r.wrongTurn, fmt.Sprintf("%s: turn %d, want %d", input.ID, r.turn, want))
				}
				r.skills = append(r.skills, input.ID)
			}
		}
	}
	if !stopped {
		return errors.New("no final stop event")
	}
	return nil
}

type trial struct {
	Scenario    string   `json:"scenario"`
	Artifacts   string   `json:"artifacts,omitempty"`
	Rubric      string   `json:"rubric_sha256"`
	Repeat      int      `json:"repeat"`
	Session     string   `json:"session"`
	Verdict     string   `json:"verdict"`
	Loaded      []string `json:"loaded"`
	Missing     []string `json:"missing"`
	Unexpected  []string `json:"unexpected"`
	WrongTurn   []string `json:"wrong_turn,omitempty"`
	Conditional []string `json:"conditional"`
	Optional    []string `json:"optional"`
	Note        string   `json:"note,omitempty"`
}

func (r result) grade() trial {
	t := trial{Scenario: r.sc.name, Artifacts: r.artifacts, Rubric: r.sc.rubric, Repeat: r.repeat, Session: r.session, Loaded: r.skills, Note: r.note, Verdict: "incomplete"}
	if r.note != "" || r.session == "" {
		return t
	}
	e := r.sc.skills
	t.WrongTurn = r.wrongTurn
	for _, id := range e.Required {
		if !slices.Contains(r.skills, id) {
			t.Missing = append(t.Missing, id)
		}
	}
	for _, id := range e.Optional {
		if slices.Contains(r.skills, id) {
			t.Optional = append(t.Optional, id)
		}
	}
	for _, id := range r.attempts {
		if slices.Contains(e.Conditional, id) {
			t.Conditional = append(t.Conditional, id)
		} else if !slices.Contains(e.Required, id) && !slices.Contains(e.Optional, id) {
			t.Unexpected = append(t.Unexpected, id)
		}
	}
	t.Verdict = "pass"
	if len(t.Missing)+len(t.Unexpected)+len(t.WrongTurn) > 0 {
		t.Verdict = "fail"
	}
	return t
}

type round struct {
	Model      string  `json:"model"`
	Planned    int     `json:"planned"`
	Passed     int     `json:"passed"`
	Failed     int     `json:"failed"`
	Incomplete int     `json:"incomplete"`
	MetTarget  bool    `json:"met_target"`
	Trials     []trial `json:"trials"`
}

func gradeRound(results []result) round {
	g := round{Planned: len(results)}
	for _, r := range results {
		t := r.grade()
		switch t.Verdict {
		case "pass":
			g.Passed++
		case "fail":
			g.Failed++
		default:
			g.Incomplete++
		}
		g.Trials = append(g.Trials, t)
	}
	g.MetTarget = g.Incomplete == 0 && 100*g.Passed > 95*g.Planned
	return g
}

func (g round) summary() string {
	return fmt.Sprintf("Static invocation screen: %d/%d planned trials passed (%.2f%%), %d failed, %d incomplete. Screen complete and above 95%%: %t. Conditional use and behavior require audit.",
		g.Passed, g.Planned, 100*float64(g.Passed)/float64(max(1, g.Planned)), g.Failed, g.Incomplete, g.MetTarget)
}

func (g round) writeMarkdown(b *strings.Builder) {
	fmt.Fprintln(b, g.summary())
	b.WriteString("\n| Scenario | Passed | Failed | Incomplete |\n| --- | --- | --- | --- |\n")
	for i := 0; i < len(g.Trials); {
		name := g.Trials[i].Scenario
		counts := map[string]int{}
		start := i
		for i < len(g.Trials) && g.Trials[i].Scenario == name {
			counts[g.Trials[i].Verdict]++
			i++
		}
		fmt.Fprintf(b, "| %s | %d/%d | %d | %d |\n", name, counts["pass"], i-start, counts["fail"], counts["incomplete"])
	}
	b.WriteString("\n| Scenario | Run | Verdict | Missing | Unexpected | Wrong turn | Conditional attempts | Optional used |\n| --- | --- | --- | --- | --- | --- | --- | --- |\n")
	for _, t := range g.Trials {
		fmt.Fprintf(b, "| %s | %d | %s | %s | %s | %s | %s | %s |\n", t.Scenario, t.Repeat, t.Verdict, cell(strings.Join(t.Missing, ", ")), cell(strings.Join(t.Unexpected, ", ")), cell(strings.Join(t.WrongTurn, ", ")), cell(strings.Join(t.Conditional, ", ")), cell(strings.Join(t.Optional, ", ")))
	}
	b.WriteString("\n## Evidence\n\n")
}

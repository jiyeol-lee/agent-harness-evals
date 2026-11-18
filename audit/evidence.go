package main

import (
	"bytes"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
	"os"
	"strings"
)

type Event struct {
	Line, Turn                              int
	Start, End                              int64
	Type, Tool, Status, Skill, Text, Output string
	Input                                   json.RawMessage
}

type Evidence struct {
	ID, Repeat                                             int
	Scenario, Sandbox, Fixture, Session, Transcript, Final string
	Events                                                 []Event
	Required, Conditional, Optional, NotExpected           []string
}

type Check struct {
	Name     string `json:"name"`
	Status   string `json:"status"`
	Evidence string `json:"evidence"`
}

const (
	Pass   = "pass"
	Fail   = "fail"
	Review = "review"
)

type ReviewRecord struct {
	Session     string                `json:"session"`
	Reviewer    string                `json:"reviewer"`
	Dimensions  map[string]Assessment `json:"dimensions"`
	Resolutions map[string]Resolution `json:"resolutions,omitempty"`
}

type Assessment struct {
	Status   string `json:"status"`
	Evidence string `json:"evidence"`
}

type Resolution struct {
	Status   string `json:"status"`
	Evidence string `json:"evidence"`
	Trigger  *int   `json:"trigger,omitempty"`
}

// A reader judges whether a decision occurred. The transcript, not the
// reader's verdict, establishes whether a skill arrived in time.
func resolve(checks []Check, e Evidence, record ReviewRecord) {
	for i := range checks {
		c := &checks[i]
		r, ok := record.Resolutions[c.Name]
		if c.Status == Fail || !ok || strings.TrimSpace(r.Evidence) == "" {
			continue
		}
		c.Status = r.Status
		if id, conditional := strings.CutPrefix(c.Name, "conditional:"); conditional && r.Status != Review {
			status, why := triggerVerdict(id, e.Events, r.Trigger)
			if status != Pass {
				c.Status = status
			}
			c.Evidence += "; " + why
		}
		c.Evidence += "; review: " + r.Evidence
	}
}

func repeatChecks(events []Event) []Check {
	first := map[string]int{}
	var checks []Check
	for _, ev := range events {
		if ev.Tool != "skill" || ev.Status != "completed" {
			continue
		}
		if line, ok := first[ev.Skill]; ok {
			checks = append(checks, Check{"timing:reload:" + ev.Skill, Fail, fmt.Sprintf("completed twice at lines %d and %d", line, ev.Line)})
		} else {
			first[ev.Skill] = ev.Line
		}
	}
	return checks
}

func readReviews(path string) (map[string]ReviewRecord, error) {
	records := make(map[string]ReviewRecord)
	if path == "" {
		return records, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	for i, line := range bytes.Split(data, []byte("\n")) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var r ReviewRecord
		// Reject duplicate fields rather than silently taking the last verdict.
		if err := jsonv2.Unmarshal(line, &r, jsonv2.RejectUnknownMembers(true)); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, i+1, err)
		}
		r.Reviewer = strings.TrimSpace(r.Reviewer)
		if strings.TrimSpace(r.Session) == "" || r.Reviewer == "" || len(r.Dimensions) != len(axes) {
			return nil, fmt.Errorf("%s:%d: need one record with session, reviewer and all three dimensions", path, i+1)
		}
		for _, axis := range axes {
			d := r.Dimensions[axis]
			if !validStatus(d.Status) || strings.TrimSpace(d.Evidence) == "" {
				return nil, fmt.Errorf("%s:%d: need %s status and evidence", path, i+1, axis)
			}
		}
		if _, ok := records[r.Session]; ok {
			return nil, fmt.Errorf("%s:%d: duplicate review of %s", path, i+1, r.Session)
		}
		for name, v := range r.Resolutions {
			if name == "" || strings.TrimSpace(v.Evidence) == "" || !validStatus(v.Status) || v.Trigger != nil && (*v.Trigger < 0 || !strings.HasPrefix(name, "conditional:")) {
				return nil, fmt.Errorf("%s:%d: invalid resolution %q", path, i+1, name)
			}
		}
		records[r.Session] = r
	}
	return records, nil
}

func readTrace(e *Evidence) error {
	data, err := os.ReadFile(e.Transcript)
	if err != nil {
		return err
	}
	turn := 1
	stopped := false
	for i, line := range bytes.Split(data, []byte("\n")) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var raw struct {
			Type, SessionID string
			Part            struct {
				Tool, Text, Reason string
				Time               struct{ Start, End int64 }
				State              struct {
					Status, Output string
					Input          json.RawMessage
					Time           struct{ Start, End int64 }
				}
			}
		}
		if err := json.Unmarshal(line, &raw); err != nil {
			return fmt.Errorf("line %d: %w", i+1, err)
		}
		if raw.SessionID != e.Session || raw.Type == "error" {
			return fmt.Errorf("line %d: error or session mismatch", i+1)
		}
		p := raw.Part
		event := Event{Line: i + 1, Turn: turn, Type: raw.Type, Tool: p.Tool, Text: p.Text, Status: p.State.Status, Input: p.State.Input, Output: p.State.Output, Start: p.State.Time.Start, End: p.State.Time.End}
		if raw.Type == "text" {
			event.Start, event.End = p.Time.Start, p.Time.End
		}
		if p.Tool == "skill" {
			var input struct{ ID string }
			if err := json.Unmarshal(p.State.Input, &input); err != nil || input.ID == "" {
				return fmt.Errorf("line %d: malformed skill call", i+1)
			}
			event.Skill = input.ID
		}
		if raw.Type == "text" && strings.TrimSpace(p.Text) != "" {
			e.Final = p.Text
		}
		e.Events = append(e.Events, event)
		stopped = raw.Type == "step_finish" && p.Reason == "stop"
		if stopped {
			turn++
		}
	}
	if !stopped {
		return fmt.Errorf("%s: missing final stop", e.Transcript)
	}
	return nil
}

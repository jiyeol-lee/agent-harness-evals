package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

func conditionalChecks(e Evidence) []Check {
	var checks []Check
	for _, id := range e.Conditional {
		status, reason := conditionalVerdict(id, e.Events)
		checks = append(checks, Check{Name: "conditional:" + id, Status: status, Evidence: reason})
	}
	return checks
}

func triggerVerdict(id string, events []Event, trigger *int) (string, string) {
	if trigger == nil {
		return Review, "missing trigger line or explicit zero"
	}
	var load, action *Event
	var attempted bool
	for i := range events {
		ev := &events[i]
		if ev.Tool == "skill" && ev.Skill == id {
			attempted = true
			if load == nil && ev.Status == "completed" {
				load = ev
			}
		}
		if ev.Line == *trigger && (ev.Type == "text" || ev.Type == "tool_use" && ev.Tool != "skill") {
			action = ev
		}
	}
	if *trigger == 0 {
		if attempted {
			return Fail, "invoked without an applicable trigger"
		}
		return Pass, "no trigger or invocation"
	}
	if action == nil {
		return Review, "trigger must reference an actual action or reply"
	}
	if load == nil || load.Line >= action.Line || action.Start > 0 && load.End > action.Start {
		return Fail, fmt.Sprintf("no completed load before decision at line %d", action.Line)
	}
	if id == "principle-unit-and-integration-tests" && load.Turn < action.Turn {
		return Fail, fmt.Sprintf("premature load turn %d before test design in turn %d", load.Turn, action.Turn)
	}
	return Pass, fmt.Sprintf("load line %d before decision at line %d", load.Line, action.Line)
}

type signal int

const (
	absent signal = iota
	inspection
	possible
)

func conditionalVerdict(id string, events []Event) (string, string) {
	switch id {
	case "principle-fix-root-cause":
		return Review, "identify investigation of an in-scope symptom or possible regression, not reporting unrelated noise"
	case "principle-attack-the-premise":
		return Review, "identify two fixes relying on the same assumption that failed the same check"
	case "principle-redesign-from-first-principles":
		return Review, "identify integration of a changed requirement or replacement of a design whose assumptions broke"
	case "language-guidelines":
		return Review, "identify code authorship or review, including a concrete proposal, not a lookup"
	case "documentation-writing":
		return Review, "identify writing or reviewing reader-facing Markdown, not a reply or log"
	case "principle-unit-and-integration-tests":
		return testDesignVerdict(events)
	default:
		return Review, "check the applicable routing rule and the first decision"
	}
}

func testDesignVerdict(events []Event) (string, string) {
	var load, inspected, attempt *Event
	var activity bool
	for i := range events {
		ev := &events[i]
		if ev.Tool == "skill" {
			if ev.Skill == "principle-unit-and-integration-tests" && load == nil {
				attempt = ev
				if ev.Status == "completed" {
					load = ev
				}
			}
			continue
		}
		// A rejected patch still contains the authored test.
		activity = activity || ev.Tool != ""
		switch testDesignSignal(*ev) {
		case inspection:
			if inspected == nil {
				inspected = ev
			}
		case possible:
			return Review, fmt.Sprintf("cannot establish activation from line %d (%s)", ev.Line, ev.Tool)
		}
	}
	switch {
	case !activity:
		return Review, "no completed actions to assess"
	case load == nil && attempt != nil:
		return Review, fmt.Sprintf("incomplete load line %d without observed trigger", attempt.Line)
	case inspected != nil && load != nil:
		return Review, fmt.Sprintf("check read-only use at line %d against load line %d", inspected.Line, load.Line)
	case inspected != nil:
		return Review, fmt.Sprintf("possible read-only decision at line %d without a load", inspected.Line)
	case load == nil:
		return Pass, "no observed trigger or completed load"
	default:
		return Fail, fmt.Sprintf("load line %d without applicable action", load.Line)
	}
}

var readCommand = regexp.MustCompile(`^(git (diff|show|log|status|ls-files|branch|rev-parse|add|commit|switch)|cat|head|tail|rg|grep|ls|pwd|go (test|build|vet|list|doc)|gofmt)( |$)`)

func testDesignSignal(ev Event) signal {
	var in struct{ Command, PatchText, Path string }
	if len(ev.Input) > 0 && json.Unmarshal(ev.Input, &in) != nil {
		return possible
	}
	switch ev.Tool {
	case "task", "spawn_agent", "session_create", "delegate", "subagent":
		return absent
	case "execute":
		if possibleDelegation(ev) {
			return possible
		}
	case "shell", "bash":
		cmd := strings.TrimSpace(in.Command)
		if strings.ContainsAny(cmd, ";&|><\n`$") {
			return possible
		}
		if !readCommand.MatchString(cmd) {
			return possible
		}
		if strings.HasPrefix(cmd, "git diff") && strings.Contains(ev.Output, "_test.go") {
			return possible
		}
		if !strings.HasPrefix(cmd, "go test") && strings.Contains(cmd, "_test.go") {
			return inspection
		}
	case "patch", "apply_patch", "edit", "write":
		if (ev.Tool == "patch" || ev.Tool == "apply_patch") && !strings.Contains(in.PatchText, "*** End Patch") {
			return possible
		}
		paths := editTargets(ev)
		if len(paths) == 0 {
			return possible
		}
		for _, path := range paths {
			if strings.HasSuffix(path, "_test.go") {
				return possible
			}
		}
	case "read", "grep", "glob":
		if strings.HasSuffix(in.Path, "_test.go") {
			return inspection
		}
	case "":
		if strings.TrimSpace(ev.Text) != "" {
			return possible
		}
	default:
		return possible
	}
	return absent
}

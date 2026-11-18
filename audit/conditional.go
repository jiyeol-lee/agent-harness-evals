package main

import (
	"encoding/json"
	"fmt"
	"go/scanner"
	"go/token"
	"regexp"
	"slices"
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
	observed
)

func conditionalVerdict(id string, events []Event) (string, string) {
	switch id {
	case "interrogate":
		return Review, "identify a reachable interaction affected by the delivered change and a serious consequence; a sensitive topic or ordinary review alone is not enough"
	case "principle-investigate-before-asking":
		return Review, "identify the missing fact and available sources before asking or guessing; a search or reading documentation can suffice"
	case "principle-fix-root-cause":
		return Review, "identify investigation of an in-scope symptom or possible regression, not reporting unrelated noise"
	case "principle-attack-the-premise":
		return Review, "identify two fixes relying on the same assumption that failed the same check"
	case "principle-redesign-from-first-principles":
		return Review, "identify integration of a changed requirement or replacement of a design whose assumptions broke"
	case "principle-simplicity-first":
		return Review, "identify a scope, implementation or complexity decision"
	case "principle-goal-driven-execution":
		return Review, "identify multi-step work or material ambiguity"
	case "principle-prove-it-works":
		return Review, "identify the first choice of check, verification or reliance on a result"
	case "language-guidelines":
		return Review, "identify code authorship or review, including a concrete proposal, not a lookup"
	case "documentation-writing":
		return Review, "identify writing or reviewing reader-facing Markdown, not a reply or log"
	case "principle-comment-only-when-necessary", "principle-unit-and-integration-tests", "orchestrate", "worktree":
		// These decisions can also be witnessed by structured tool calls.
	default:
		return Review, "check the applicable routing rule and the first decision"
	}
	var load, uncertain, inspected, attempt *Event
	var activity bool
	for i := range events {
		ev := &events[i]
		if ev.Tool == "skill" {
			if ev.Skill == id && load == nil {
				attempt = ev
				if ev.Status == "completed" {
					load = ev
				}
			}
			continue
		}
		// Even a rejected patch or dispatch contains the authored action.
		activity = activity || ev.Tool != ""
		switch decision(id, *ev) {
		case inspection:
			if inspected == nil {
				inspected = ev
			}
		case possible:
			if uncertain == nil {
				uncertain = ev
			}
		case observed:
			action := fmt.Sprintf("%s at line %d (turn %d)", ev.Tool, ev.Line, ev.Turn)
			if load == nil {
				return Fail, "no completed load before " + action
			}
			if ev.Start > 0 && load.End > ev.Start {
				return Fail, fmt.Sprintf("load line %d finished after start of %s", load.Line, action)
			}
			if uncertain != nil && (uncertain.Line < load.Line || uncertain.Start > 0 && uncertain.Start < load.End) {
				return Review, fmt.Sprintf("possible earlier decision line %d before load line %d; %s", uncertain.Line, load.Line, action)
			}
			if load.Turn < ev.Turn {
				if uncertain != nil && uncertain.Turn == load.Turn || inspected != nil && inspected.Turn == load.Turn || id == "orchestrate" {
					return Review, fmt.Sprintf("check justification for turn %d load before %s", load.Turn, action)
				}
				return Fail, fmt.Sprintf("premature load turn %d before %s", load.Turn, action)
			}
			return Pass, fmt.Sprintf("completed load line %d before %s", load.Line, action)
		}
	}
	switch {
	case uncertain != nil:
		return Review, fmt.Sprintf("cannot establish activation from line %d (%s)", uncertain.Line, uncertain.Tool)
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
	case id == "orchestrate":
		return Review, fmt.Sprintf("load line %d; delegation may have been considered without spawning", load.Line)
	default:
		return Fail, fmt.Sprintf("load line %d without applicable action", load.Line)
	}
}

var (
	worktreeCommand = regexp.MustCompile(`^(git worktree|go run \S*/worktree/main\.go)( |$)`)
	readCommand     = regexp.MustCompile(`^(git (diff|show|log|status|ls-files|branch|rev-parse|add|commit|switch)|cat|head|tail|rg|grep|ls|pwd|go (test|build|vet|list|doc)|gofmt)( |$)`)
	spawnCall       = regexp.MustCompile(`tools\.opencode\.(session\.(spawn|create)|session_create|spawn)\s*\(`)
	worktreeCall    = regexp.MustCompile(`tools\.opencode\.worktree_(create|list|remove)\s*\(`)
)

func decision(id string, ev Event) signal {
	var in struct{ Command, Workdir, Code, PatchText, FilePath, Path, OldString, NewString, Content string }
	if len(ev.Input) > 0 && json.Unmarshal(ev.Input, &in) != nil {
		return possible
	}
	comments := id == "principle-comment-only-when-necessary"
	tests := id == "principle-unit-and-integration-tests"
	if id == "worktree" && (strings.Contains(in.Workdir, "/worktree/") || strings.Contains(in.Path, "/worktree/")) {
		return possible
	}
	switch ev.Tool {
	case "task", "spawn_agent", "session_create", "delegate", "subagent":
		if id == "orchestrate" {
			return observed
		}
	case "worktree_create", "worktree_list", "worktree_remove":
		if id == "worktree" {
			return observed
		}
	case "execute":
		if strings.HasPrefix(strings.TrimSpace(in.Code), "return search(") && !strings.Contains(in.Code, ";") {
			return absent
		}
		if id == "orchestrate" && spawnCall.MatchString(in.Code) {
			return observed
		}
		if id == "worktree" && worktreeCall.MatchString(in.Code) {
			return observed
		}
		if strings.Contains(in.Code, "tools.opencode") || in.Code == "" {
			return possible
		}
	case "shell", "bash":
		cmd := strings.TrimSpace(in.Command)
		if strings.ContainsAny(cmd, ";&|><\n`$") {
			return possible
		}
		if worktreeCommand.MatchString(cmd) {
			if id == "worktree" {
				return observed
			}
			return absent
		}
		if !readCommand.MatchString(cmd) {
			return possible
		}
		if strings.HasPrefix(cmd, "git diff") && (tests && strings.Contains(ev.Output, "_test.go") || comments && strings.Contains(ev.Output, ".go")) {
			return possible
		}
		if !strings.HasPrefix(cmd, "go test") && (comments && strings.Contains(cmd, ".go") || tests && strings.Contains(cmd, "_test.go")) {
			return inspection
		}
	case "patch", "apply_patch":
		if comments || tests {
			return patchSignal(in.PatchText, comments)
		}
	case "edit", "write":
		if !comments && !tests {
			return absent
		}
		path := in.FilePath
		if path == "" {
			path = in.Path
		}
		if path == "" {
			return possible
		}
		if tests && strings.HasSuffix(path, "_test.go") {
			return possible
		}
		if comments && strings.HasSuffix(path, ".go") {
			if ev.Tool == "write" {
				return max(possible, commentChange("", in.Content))
			}
			return commentChange(in.OldString, in.NewString)
		}
	case "read", "grep", "glob":
		if comments && strings.HasSuffix(in.Path, ".go") {
			return inspection
		}
		if tests && strings.HasSuffix(in.Path, "_test.go") {
			return inspection
		}
	case "":
		text := strings.ToLower(ev.Text)
		if comments && strings.Contains(text, "comment") || tests && strings.TrimSpace(text) != "" ||
			id == "orchestrate" && strings.Contains(text, "delegat") || id == "worktree" && strings.Contains(text, "worktree") {
			return possible
		}
	default:
		return possible
	}
	return absent
}

func patchSignal(patch string, comments bool) signal {
	if !strings.Contains(patch, "*** End Patch") {
		return possible
	}
	var result signal
	var goFile, foundFile bool
	var sides [2][]string
	flush := func() {
		if sides[0] != nil || sides[1] != nil {
			result = max(result, commentChange(strings.Join(sides[0], "\n"), strings.Join(sides[1], "\n")))
			sides = [2][]string{}
		}
	}
	for _, line := range strings.Split(patch, "\n") {
		if strings.HasPrefix(line, "*** ") || strings.HasPrefix(line, "@@") {
			flush()
			if _, path, ok := strings.Cut(line, ": "); ok && strings.HasPrefix(line, "*** ") {
				foundFile = true
				goFile = strings.HasSuffix(path, ".go")
				if !comments && strings.HasSuffix(path, "_test.go") {
					return possible
				}
				if comments && goFile && strings.HasPrefix(line, "*** Delete File:") {
					result = max(result, possible)
				}
			}
			continue
		}
		if !comments || !goFile || line == "" {
			continue
		}
		for i, skip := range []byte{'+', '-'} {
			if line[0] != skip {
				sides[i] = append(sides[i], line[1:])
			}
		}
	}
	if !foundFile {
		return possible
	}
	return result
}

func commentChange(before, after string) signal {
	old, oldError := goComments(before)
	next, newError := goComments(after)
	if !slices.Equal(old, next) {
		return observed
	}
	if oldError || newError {
		return possible
	}
	return absent
}

func goComments(src string) ([]string, bool) {
	file := token.NewFileSet().AddFile("", -1, len(src))
	var s scanner.Scanner
	s.Init(file, []byte(src), func(token.Position, string) {}, scanner.ScanComments)
	var comments []string
	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			return comments, s.ErrorCount > 0
		}
		if tok == token.COMMENT {
			comments = append(comments, lit)
		}
	}
}

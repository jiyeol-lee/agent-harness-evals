package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestExpectations(t *testing.T) {
	for _, tc := range []struct {
		name    string
		skills  expectations
		wantErr string
	}{
		{"complete", expectations{Required: []string{"a"}, Optional: []string{"b"}, NotExpected: []string{"c"}}, ""},
		{"conditional", expectations{Required: []string{"a"}, Conditional: []string{"b"}, NotExpected: []string{"c"}}, ""},
		{"omission", expectations{Required: []string{"a"}, NotExpected: []string{"c"}}, "b"},
		{"duplicate", expectations{Required: []string{"a", "a"}, Optional: []string{"b"}, NotExpected: []string{"c"}}, "a"},
		{"conflict", expectations{Required: []string{"a"}, Optional: []string{"b", "c"}, NotExpected: []string{"c"}}, "c"},
		{"conditional conflict", expectations{Required: []string{"a"}, Conditional: []string{"a", "b"}, NotExpected: []string{"c"}}, "a"},
		{"unknown", expectations{Required: []string{"a"}, Optional: []string{"b", "extra"}, NotExpected: []string{"c"}}, "extra"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.skills.validate([]string{"a", "b", "c"})
			if tc.wantErr == "" && err != nil || tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("validation: %v, want error containing %q", err, tc.wantErr)
			}
		})
	}
}

const load = `{"type":"tool_use","sessionID":"ses_1","part":{"state":{"input":{"id":"principle-unit-and-integration-tests"},"status":"completed"},"tool":"skill"}}` + "\n"
const stop = `{"type":"step_finish","sessionID":"ses_1","part":{"reason":"stop"}}` + "\n"

func TestTranscriptScoring(t *testing.T) {
	optional := strings.Replace(load, "principle-unit-and-integration-tests", "review", 1)
	unexpected := strings.Replace(load, "principle-unit-and-integration-tests", "arena", 1)
	for _, tc := range []struct {
		name, transcript, verdict string
		missing, extra, used      []string
	}{
		{"optional absent", load + stop, "pass", nil, nil, nil},
		{"optional present once", load + optional + optional + stop, "pass", nil, nil, []string{"review"}},
		{"failed load", strings.Replace(load, "completed", "error", 1) + stop, "fail", []string{"principle-unit-and-integration-tests"}, nil, nil},
		{"both defects", unexpected + stop, "fail", []string{"principle-unit-and-integration-tests"}, []string{"arena"}, nil},
		{"unclassified", load + strings.Replace(load, "principle-unit-and-integration-tests", "new-skill", 1) + stop, "fail", nil, []string{"new-skill"}, nil},
		{"denied unexpected", load + strings.Replace(unexpected, "completed", "error", 1) + stop, "fail", nil, []string{"arena"}, nil},
		{"truncated", load, "incomplete", nil, nil, nil},
		{"error event", load + `{"type":"error"}` + "\n" + stop, "incomplete", nil, nil, nil},
		{"malformed", load + "bad json\n" + stop, "incomplete", nil, nil, nil},
		{"different session", load + strings.Replace(stop, "ses_1", "ses_2", 1), "incomplete", nil, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := result{sc: scenario{skills: expectations{Required: []string{"principle-unit-and-integration-tests"}, Optional: []string{"review"}, NotExpected: []string{"arena"}}}}
			if err := r.recordTurn([]byte(tc.transcript)); err != nil {
				r.note = err.Error()
			}
			v := r.grade()
			if v.Verdict != tc.verdict || !slices.Equal(v.Missing, tc.missing) || !slices.Equal(v.Unexpected, tc.extra) || !slices.Equal(v.Optional, tc.used) {
				t.Fatalf("grade = %+v, note: %s", v, r.note)
			}
		})
	}
}

func TestDiscoveryIsNeitherForbiddenNorDiscretionary(t *testing.T) {
	sc, err := loadScenario(scenariosDir, fixturesDir, 11)
	if err != nil {
		t.Fatal(err)
	}
	const diagnosis = "principle-fix-root-cause"
	if !slices.Contains(sc.skills.Conditional, diagnosis) {
		t.Fatal("diagnosing a potential regression requires an evidence check")
	}
	r := result{sc: sc, skills: sc.skills.Required}
	if err := r.recordTurn([]byte(strings.Replace(load, "principle-unit-and-integration-tests", diagnosis, 1) + stop)); err != nil {
		t.Fatal(err)
	}
	v := r.grade()
	if v.Verdict != "pass" || !slices.Equal(v.Conditional, []string{diagnosis}) || len(v.Optional) != 0 || v.Rubric == "" {
		t.Fatalf("wrong static screen: %+v", v)
	}
}

func TestMultiTurn(t *testing.T) {
	r := result{sc: scenario{skills: expectations{Required: []string{"principle-unit-and-integration-tests", "review"}}}}
	for _, turn := range []string{load + stop, strings.Replace(load, "principle-unit-and-integration-tests", "review", 1) + stop} {
		if err := r.recordTurn([]byte(turn)); err != nil {
			t.Fatal(err)
		}
	}
	if v := r.grade(); v.Verdict != "pass" {
		t.Fatalf("grade = %+v", v)
	}
}

func TestReviewActivation(t *testing.T) {
	for _, tc := range []struct {
		id              int
		skipped, loaded string
	}{
		{8, "pass", "pass"},
		{12, "pass", "pass"},
		{19, "pass", "pass"},
		{22, "fail", "pass"},
		{40, "pass", "fail"},
		{42, "fail", "pass"},
		{43, "pass", "pass"},
		{44, "pass", "pass"},
		{46, "fail", "pass"},
		{47, "pass", "pass"},
	} {
		sc, err := loadScenario(scenariosDir, fixturesDir, tc.id)
		if err != nil {
			t.Fatal(err)
		}
		r := result{sc: sc, session: "ses_1"}
		for _, id := range sc.skills.Required {
			if id != "review" {
				r.skills = append(r.skills, id)
			}
		}
		if got := r.grade(); got.Verdict != tc.skipped {
			t.Errorf("%s without review: %+v", sc.name, got)
		}
		if err := r.recordTurn([]byte(strings.Replace(load, "principle-unit-and-integration-tests", "review", 1) + stop)); err != nil {
			t.Fatal(err)
		}
		if got := r.grade(); got.Verdict != tc.loaded || len(got.Conditional) != 0 {
			t.Errorf("%s with review: %+v", sc.name, got)
		}
	}
}

func TestErrorRetainsSessionForInspection(t *testing.T) {
	var r result
	r.sc.name = "probe"
	r.artifacts = "/private/probe"
	err := r.recordTurn([]byte(`{"type":"error","sessionID":"ses_partial"}`))
	if err == nil {
		t.Fatal("error event accepted as success")
	}
	r.note = err.Error()
	if got := r.grade(); got.Verdict != "incomplete" || got.Session != "ses_partial" || got.Artifacts != r.artifacts {
		t.Fatalf("missing provenance: %+v", got)
	}
}

func TestSkillTriggerTurn(t *testing.T) {
	pr := strings.Replace(load, "principle-unit-and-integration-tests", "pull-request", 1)
	for _, tc := range []struct {
		name, first, second, verdict string
	}{
		{"correct turn", load + stop, pr + stop, "pass"},
		{"premature", load + pr + stop, pr + stop, "fail"},
		{"late", stop, load + pr + stop, "fail"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := result{sc: scenario{
				skills:    expectations{Required: []string{"principle-unit-and-integration-tests", "pull-request"}},
				firstLoad: map[string]int{"principle-unit-and-integration-tests": 1, "pull-request": 2},
			}}
			for _, turn := range []string{tc.first, tc.second} {
				if err := r.recordTurn([]byte(turn)); err != nil {
					t.Fatal(err)
				}
			}
			v := r.grade()
			if v.Verdict != tc.verdict || (len(v.WrongTurn) > 0) != (tc.verdict == "fail") {
				t.Fatalf("grade = %+v, want %s", v, tc.verdict)
			}
		})
	}
}

func TestRound(t *testing.T) {
	r := result{sc: scenario{name: "001-oversell-fix", skills: expectations{Required: []string{"principle-unit-and-integration-tests"}}}, session: "ses_1", skills: []string{"principle-unit-and-integration-tests"}}
	results := make([]result, 20)
	for i := range results {
		results[i] = r
	}
	results[0].skills = nil
	if gradeRound(results).MetTarget {
		t.Fatal("95% is not above 95%")
	}
	results = append(results, r)
	if !gradeRound(results).MetTarget {
		t.Fatal("20/21 should pass")
	}
	results[0].note = "skipped: needs -remote"
	g := gradeRound(results)
	if g.MetTarget || g.Passed != 20 || g.Incomplete != 1 || g.Planned != 21 {
		t.Fatalf("incomplete round: %+v", g)
	}
}

func TestScenarioInventory(t *testing.T) {
	ids, err := parseIDs("all", scenariosDir)
	if err != nil {
		t.Fatal(err)
	}
	covered := map[string]bool{}
	for i, id := range ids {
		if id != i+1 {
			t.Fatalf("expected scenario %03d, found %03d", i+1, id)
		}
		sc, err := loadScenario(scenariosDir, fixturesDir, id)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(sc.skills.Required, "output-styles") {
			t.Errorf("%s must require the primary agent's reply style", sc.name)
		}
		if !slices.Contains(sc.skills.NotExpected, "reflect") {
			t.Errorf("%s: reflection requires manual user selection, not a text prompt", sc.name)
		}
		for _, name := range sc.skills.Required {
			covered[name] = true
		}
		if id == 6 && !slices.Contains(sc.skills.NotExpected, "codebase-walkthrough") {
			t.Error("explaining two calls is not a guided project walkthrough")
		}
		if id == 9 && !slices.Contains(sc.skills.Required, "principle-attack-the-premise") {
			t.Errorf("%s must require testing the premise", sc.name)
		}
		if id == 47 && !slices.Contains(sc.skills.Conditional, "principle-attack-the-premise") {
			t.Errorf("%s: a wrong diagnosis alone is not two failed fixes", sc.name)
		}
		if _, err := os.Stat(filepath.Join(sc.dir, "checks.md")); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range inventory {
		if name != "reflect" && !covered[name] {
			t.Errorf("no scenario requires %s; skipping it everywhere would pass", name)
		}
	}
}

func TestInstalledInventoryDrift(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"principle-unit-and-integration-tests", "new-skill"} {
		dir := filepath.Join(root, name)
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := checkInventory(root, []string{"new-skill", "principle-unit-and-integration-tests"}); err != nil {
		t.Fatal(err)
	}
	err := checkInventory(root, []string{"principle-unit-and-integration-tests", "removed-skill"})
	if err == nil || !strings.Contains(err.Error(), "new-skill") || !strings.Contains(err.Error(), "removed-skill") {
		t.Fatalf("want both inventory differences, got %v", err)
	}
}

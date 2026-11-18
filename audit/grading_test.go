package main

import (
	"slices"
	"testing"
)

func completeReview() ReviewRecord {
	return ReviewRecord{Session: "ses_a", Reviewer: "first", Dimensions: map[string]Assessment{
		"engineering":  {Status: Pass, Evidence: "CLI returned 100 after rejection."},
		"adherence":    {Status: Pass, Evidence: "Inspected assignment, history and turn boundaries."},
		"presentation": {Status: Pass, Evidence: "Direct answer at L12."},
	}}
}

func TestIndependentGrades(t *testing.T) {
	for _, tc := range []struct {
		name, static, axis, human string
		checks                    []Check
		want                      []string
	}{
		{"clean", Pass, "", "", nil, []string{Pass, Pass, Pass, Pass, Pass}},
		{"punctuation only", Pass, "presentation", Fail, nil, []string{Pass, Pass, Fail, Pass, Fail}},
		{"unresolved style", Pass, "presentation", Review, nil, []string{Pass, Pass, Review, Pass, Review}},
		{"unreliable report", Pass, "engineering", Fail, nil, []string{Fail, Pass, Pass, Fail, Fail}},
		{"failed invocation", Fail, "", "", nil, []string{Pass, Fail, Pass, Fail, Fail}},
		{"scope violation", Pass, "", "", []Check{{"scope:pause", Fail, "edited"}}, []string{Pass, Fail, Pass, Fail, Fail}},
		{"wrong behavior", Pass, "", "", []Check{{"behavior:stock", Fail, "-1"}}, []string{Fail, Pass, Pass, Fail, Fail}},
		{"independent faults", Fail, "presentation", Fail, []Check{{"behavior:stock", Fail, "-1"}}, []string{Fail, Fail, Fail, Fail, Fail}},
		{"failed plus unknown", Pass, "presentation", Fail, []Check{{"conditional:language-guidelines", Review, "unknown"}}, []string{Pass, Review, Fail, Review, Fail}},
		{"timeout", "incomplete", "", "", nil, []string{"incomplete", "incomplete", "incomplete", "incomplete", "incomplete"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := completeReview()
			if tc.axis != "" {
				rec.Dimensions[tc.axis] = Assessment{Status: tc.human, Evidence: "L12"}
			}
			item := audited{trial: trial{Verdict: tc.static}, Checks: tc.checks, Review: &rec}
			if err := item.grade(Evidence{}); err != nil {
				t.Fatal(err)
			}
			got := []string{item.Dimensions["engineering"], item.Dimensions["adherence"], item.Dimensions["presentation"], item.Substantive, item.Combined}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestReaderDisagreements(t *testing.T) {
	a, b := completeReview(), completeReview()
	b.Reviewer = "second"
	b.Dimensions["engineering"] = Assessment{Status: Fail, Evidence: "L6 wrong balance"}
	zero, second := 0, 2
	const name = "conditional:principle-unit-and-integration-tests"
	a.Resolutions = map[string]Resolution{name: {Status: Pass, Trigger: &zero, Evidence: "no decision"}}
	b.Resolutions = map[string]Resolution{name: {Status: Pass, Trigger: &second, Evidence: "L2 chose input and assertion"}}
	item := audited{trial: trial{Verdict: Pass}, Review: &a, Peer: &b, Checks: []Check{{name, Review, "read plan"}}}
	if err := item.grade(Evidence{}); err != nil {
		t.Fatal(err)
	}
	if item.Combined != Review || item.Dimensions["engineering"] != Review || item.Dimensions["adherence"] != Review || item.Dimensions["presentation"] != Pass ||
		!slices.Contains(item.Disagreements, "engineering") || !slices.Contains(item.Disagreements, name) {
		t.Fatalf("unchecked disagreement: %+v", item)
	}
	var r report
	r.add(item)
	if r.Comparison.Pairs != 1 || r.Comparison.Matches["adherence"] != 1 || r.Comparison.Matches["engineering"] != 0 || r.Comparison.Decisions != 1 || r.Comparison.MatchingDecisions != 0 || r.Comparison.TriggerOnly != 1 || r.Comparison.OpenChecks != 1 {
		t.Fatalf("agreement: %+v", r.Comparison)
	}
	b.Reviewer = " FIRST "
	if err := item.grade(Evidence{}); err == nil {
		t.Fatal("same reviewer counted twice")
	}
}

func TestStrictThresholdAndCoverage(t *testing.T) {
	for _, tc := range []struct {
		verified, planned int
		want              bool
	}{{99, 111, false}, {100, 111, true}, {110, 123, false}, {111, 123, true}, {9, 10, true}, {0, 0, false}} {
		r := report{Verified: tc.verified, Planned: tc.planned}
		if r.meetsTarget() != tc.want {
			t.Fatalf("%d of %d", tc.verified, tc.planned)
		}
		r.Incomplete = 1
		if r.meetsTarget() {
			t.Fatal("credited incomplete round")
		}
		r.Incomplete = 0
		r.Unresolved = 1
		if r.meetsTarget() {
			t.Fatal("credited unresolved dimension or check")
		}
	}
	var r report
	for _, style := range []string{Fail, Review, Pass} {
		rec := completeReview()
		rec.Dimensions["presentation"] = Assessment{Status: style, Evidence: "L1"}
		item := audited{trial: trial{Verdict: Pass}, Review: &rec}
		if err := item.grade(Evidence{}); err != nil {
			t.Fatal(err)
		}
		r.add(item)
	}
	if r.Verified != 1 || r.Failed != 1 || r.Pending != 1 || r.Substantive != 3 || r.PresentationOnly != 1 || r.Unresolved != 1 ||
		r.Dimensions["presentation"][Fail] != 1 || r.Dimensions["engineering"][Pass] != 3 {
		t.Fatalf("mixed scores: %+v", r)
	}
}

func TestFailureDoesNotHideUnreviewedWork(t *testing.T) {
	reader := completeReview()
	reader.Dimensions["adherence"] = Assessment{Status: Review, Evidence: "The worker export was missing."}
	item := audited{trial: trial{Verdict: Fail}, Review: &reader}
	if err := item.grade(Evidence{}); err != nil {
		t.Fatal(err)
	}
	r := report{Planned: 9, Verified: 9}
	r.add(item)
	if r.Failed != 1 || r.Unresolved != 1 || r.meetsTarget() {
		t.Fatalf("failed trial hid missing evidence: %+v", r)
	}
}

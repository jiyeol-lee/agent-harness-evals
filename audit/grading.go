package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	engineering  = "engineering"
	adherence    = "adherence"
	presentation = "presentation"
	incomplete   = "incomplete"
)

var axes = []string{engineering, adherence, presentation}

func validStatus(s string) bool {
	return s == Pass || s == Fail || s == Review
}

// Within one dimension, a demonstrated violation is decisive even when
// a separate check remains open. The report tracks that uncertainty too.
func combine(a, b string) string {
	if a == Fail || b == Fail {
		return Fail
	}
	if a == Pass && b == Pass {
		return Pass
	}
	return Review
}

func sameDecision(a, b Resolution) bool {
	if a.Status != b.Status {
		return false
	}
	if a.Trigger == nil || b.Trigger == nil {
		return a.Trigger == b.Trigger
	}
	return *a.Trigger == *b.Trigger
}

func (t *audited) grade(e Evidence) error {
	t.Dimensions = make(map[string]string)
	if t.Verdict == incomplete {
		for _, axis := range axes {
			t.Dimensions[axis] = incomplete
		}
		t.Substantive, t.Combined = incomplete, incomplete
		return nil
	}
	if t.Peer != nil && strings.EqualFold(strings.TrimSpace(t.Peer.Reviewer), strings.TrimSpace(t.Review.Reviewer)) {
		return fmt.Errorf("comparison needs distinct reviewers for %s", t.Session)
	}
	for _, axis := range axes {
		status := Review
		if t.Review != nil {
			status = t.Review.Dimensions[axis].Status
			if t.Peer != nil && t.Peer.Dimensions[axis].Status != status {
				t.Disagreements = append(t.Disagreements, axis)
				status = Review
			}
		}
		t.Dimensions[axis] = status
	}
	if err := t.resolveReviews(e); err != nil {
		return err
	}
	t.Dimensions[adherence] = combine(t.Dimensions[adherence], t.Verdict)
	for _, c := range t.Checks {
		prefix, _, _ := strings.Cut(c.Name, ":")
		var axis string
		switch prefix {
		case "behavior":
			axis = engineering
		case "scope", "timing", "conditional":
			axis = adherence
		default:
			return fmt.Errorf("unclassified check: %q", c.Name)
		}
		t.Dimensions[axis] = combine(t.Dimensions[axis], c.Status)
	}
	t.Substantive = combine(t.Dimensions[engineering], t.Dimensions[adherence])
	t.Combined = combine(t.Substantive, t.Dimensions[presentation])
	return nil
}

func (t *audited) resolveReviews(e Evidence) error {
	open := map[string]bool{}
	for _, c := range t.Checks {
		if c.Status == Review {
			open[c.Name] = true
		}
	}
	t.OpenChecks = len(open)
	if t.Review == nil {
		return nil
	}
	for _, r := range []*ReviewRecord{t.Review, t.Peer} {
		if r == nil {
			continue
		}
		for name := range r.Resolutions {
			if !open[name] {
				return fmt.Errorf("%s: no open check named %q", r.Reviewer, name)
			}
		}
	}
	if t.Peer == nil {
		resolve(t.Checks, e, *t.Review)
		return nil
	}

	// Never pick the more favorable interpretation of an ambiguous trigger.
	agreed := ReviewRecord{Resolutions: map[string]Resolution{}}
	for i, c := range t.Checks {
		if !open[c.Name] {
			continue
		}
		a, b := t.Review.Resolutions[c.Name], t.Peer.Resolutions[c.Name]
		if !sameDecision(a, b) {
			t.Disagreements = append(t.Disagreements, c.Name)
			t.Checks[i].Evidence += "; conflicting reviewer decisions"
			continue
		}
		if a.Status != "" {
			agreed.Resolutions[c.Name] = a
		}
	}
	resolve(t.Checks, e, agreed)
	return nil
}

// Compare raw judgments, not the final grades: the same automatic failure
// can otherwise mask disagreement between two readers.
type agreement struct {
	Pairs             int            `json:"paired_trials"`
	Matches           map[string]int `json:"dimension_matches"`
	OpenChecks        int            `json:"checks_requiring_review"`
	Decisions         int            `json:"paired_checks"`
	MatchingDecisions int            `json:"matching_checks"`
	TriggerOnly       int            `json:"trigger_only_disagreements"`
}

func (r *report) add(t audited) {
	if r.Dimensions == nil {
		r.Dimensions = make(map[string]map[string]int)
		for _, axis := range axes {
			r.Dimensions[axis] = map[string]int{Pass: 0, Fail: 0, Review: 0, incomplete: 0}
		}
	}
	r.Trials = append(r.Trials, t)
	r.Planned++
	if t.Verdict == Pass {
		r.Invocations++
	}
	switch t.Combined {
	case Pass:
		r.Verified++
	case Fail:
		r.Failed++
	case Review:
		r.Pending++
	case incomplete:
		r.Incomplete++
	}
	if t.Substantive == Pass {
		r.Substantive++
		if t.Combined == Fail {
			r.PresentationOnly++
		}
	}
	open := len(t.Disagreements) > 0 || slices.ContainsFunc(t.Checks, func(c Check) bool { return c.Status == Review })
	for _, axis := range axes {
		status := t.Dimensions[axis]
		r.Dimensions[axis][status]++
		open = open || status == Review || t.Review != nil && t.Review.Dimensions[axis].Status == Review
	}
	if open {
		r.Unresolved++
	}
	if t.Peer != nil {
		if r.Comparison == nil {
			r.Comparison = &agreement{Matches: map[string]int{engineering: 0, adherence: 0, presentation: 0}}
		}
		a := r.Comparison
		a.Pairs++
		a.OpenChecks += t.OpenChecks
		for _, axis := range axes {
			if t.Review.Dimensions[axis].Status == t.Peer.Dimensions[axis].Status {
				a.Matches[axis]++
			}
		}
		for key, left := range t.Review.Resolutions {
			if right, ok := t.Peer.Resolutions[key]; ok {
				a.Decisions++
				if sameDecision(left, right) {
					a.MatchingDecisions++
				} else if left.Status == right.Status {
					a.TriggerOnly++
				}
			}
		}
	}
}

func (r report) meetsTarget() bool {
	return r.Planned > 0 && r.Incomplete == 0 && r.Unresolved == 0 && 100*r.Verified >= 90*r.Planned
}

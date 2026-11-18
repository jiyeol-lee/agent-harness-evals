// Command audit adds evidence checks to existing run results without
// rerunning the agent or changing the original invocation score.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/jiyeol-lee/agent-harness-evals/internal/rubric"
	"github.com/jiyeol-lee/agent-harness-evals/internal/runfiles"
)

const root = runfiles.TempRoot

type trial struct {
	Scenario  string   `json:"scenario"`
	Artifacts string   `json:"artifacts,omitempty"`
	Rubric    string   `json:"rubric_sha256"`
	Repeat    int      `json:"repeat"`
	Session   string   `json:"session"`
	Verdict   string   `json:"verdict"`
	Note      string   `json:"note,omitempty"`
	Loaded    []string `json:"loaded"`
}

type audited struct {
	trial
	Run           string            `json:"run"`
	Conditional   []string          `json:"conditional,omitempty"`
	Optional      []string          `json:"optional,omitempty"`
	Checks        []Check           `json:"checks"`
	Review        *ReviewRecord     `json:"review,omitempty"`
	Peer          *ReviewRecord     `json:"peer,omitempty"`
	OpenChecks    int               `json:"checks_requiring_review"`
	Disagreements []string          `json:"disagreements,omitempty"`
	Dimensions    map[string]string `json:"dimensions"`
	Substantive   string            `json:"substantive"`
	Combined      string            `json:"combined"`
}

type report struct {
	Standard         string                    `json:"standard"`
	Model            string                    `json:"model"`
	Planned          int                       `json:"planned"`
	Invocations      int                       `json:"invocation_passes"`
	Failed           int                       `json:"failed"`
	Incomplete       int                       `json:"incomplete"`
	Pending          int                       `json:"pending_review"`
	Verified         int                       `json:"verified"`
	Substantive      int                       `json:"substantive_passes"`
	PresentationOnly int                       `json:"presentation_only_failures"`
	Unresolved       int                       `json:"unresolved_trials"`
	Dimensions       map[string]map[string]int `json:"dimensions"`
	Comparison       *agreement                `json:"comparison,omitempty"`
	MetTarget        bool                      `json:"met_target"`
	Median           *medianCounts             `json:"median_of_three,omitempty"`
	Trials           []audited                 `json:"trials"`
}

type medianCounts struct {
	Scenarios  int `json:"scenarios"`
	Invocation int `json:"invocation_passes"`
	Verified   int `json:"verified"`
}

// Compare the three repeat columns without letting a majority vote erase
// individual failures. auditRuns already rejects duplicate slots.
func (r report) medians() *medianCounts {
	var invocation, verified [3]int
	scenarios := map[string]bool{}
	for _, t := range r.Trials {
		i := t.Repeat - 1
		if i < 0 || i >= 3 {
			return nil
		}
		scenarios[t.Scenario] = true
		if t.Verdict == Pass {
			invocation[i]++
		}
		if t.Combined == Pass {
			verified[i]++
		}
	}
	if len(scenarios) == 0 || len(r.Trials) != 3*len(scenarios) {
		return nil
	}
	slices.Sort(invocation[:])
	slices.Sort(verified[:])
	return &medianCounts{len(scenarios), invocation[1], verified[1]}
}

func main() {
	replay := flag.Bool("replay", false, "run behavior checks, including executing code from trusted local sandboxes")
	reviews := flag.String("reviews", "", "independent review records (JSON Lines)")
	compare := flag.String("compare", "", "second independent review file for the same sessions (JSON Lines)")
	flag.Usage = func() { fmt.Fprintln(os.Stderr, "usage: go run ./audit [flags] <run-id> ..."); flag.PrintDefaults() }
	flag.Parse()
	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}
	r, err := auditRuns(flag.Args(), *replay, *reviews, *compare)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(r); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "Selected trials: %d/%d static screen passes; %d substantive passes; %d fully verified, %d failed (%d presentation only), %d pending review, %d incomplete. Unresolved trials: %d. Complete and at least 90%% fully verified: %t\n", r.Invocations, r.Planned, r.Substantive, r.Verified, r.Failed, r.PresentationOnly, r.Pending, r.Incomplete, r.Unresolved, r.MetTarget)
	if a := r.Comparison; a != nil {
		fmt.Fprintf(os.Stderr, "Independent agreement over %d trials: engineering %d, adherence %d, presentation %d. Named checks: %d/%d exact matches; %d required a decision.\n", a.Pairs, a.Matches[engineering], a.Matches[adherence], a.Matches[presentation], a.MatchingDecisions, a.Decisions, a.OpenChecks)
	}
	if !r.MetTarget {
		os.Exit(1)
	}
}

func loadJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

func auditRuns(ids []string, replay bool, reviews, compare string) (report, error) {
	r := report{Standard: "three-dimensions-v1"}
	records, err := readReviews(reviews)
	if err != nil {
		return r, err
	}
	peers, err := readReviews(compare)
	if err != nil {
		return r, err
	}
	if compare != "" {
		if len(records) == 0 || len(records) != len(peers) {
			return r, fmt.Errorf("comparison requires two nonempty files covering the same sessions")
		}
		for session := range records {
			if _, ok := peers[session]; !ok {
				return r, fmt.Errorf("missing comparison for %s", session)
			}
		}
	}
	sessions := map[string]bool{}
	slots := map[string]bool{}
	for _, id := range ids {
		logDir, err := runfiles.Records(root, id)
		if err != nil {
			return r, err
		}
		var batch struct {
			Model   string
			Planned int
			Trials  []trial
		}
		path := filepath.Join(logDir, "results.json")
		if err := loadJSON(path, &batch); err != nil {
			return r, err
		}
		if batch.Planned < 1 || batch.Planned != len(batch.Trials) {
			return r, fmt.Errorf("%s: planned count does not match trials", path)
		}
		if r.Planned > 0 && batch.Model != r.Model {
			return r, fmt.Errorf("mixed models in %s", path)
		}
		r.Model = batch.Model
		for _, t := range batch.Trials {
			slot := fmt.Sprintf("%s #%d", t.Scenario, t.Repeat)
			if slots[slot] || (t.Session != "" && sessions[t.Session]) {
				return r, fmt.Errorf("duplicate trial or session: %s", slot)
			}
			slots[slot], sessions[t.Session] = true, true
			item := audited{trial: t, Run: id}
			if rec, ok := records[t.Session]; ok {
				item.Review = &rec
			}
			if peer, ok := peers[t.Session]; ok {
				item.Peer = &peer
			}
			switch t.Verdict {
			case "incomplete":
				if item.Review != nil {
					return r, fmt.Errorf("%s: cannot grade an incomplete trial", slot)
				}
				if err := item.grade(Evidence{}); err != nil {
					return r, err
				}
			case Pass, Fail:
				if t.Session == "" {
					return r, fmt.Errorf("%s: no session", slot)
				}
				if err := checkTrial(&item, logDir, replay); err != nil {
					return r, fmt.Errorf("%s: %w", slot, err)
				}
			default:
				return r, fmt.Errorf("%s: invalid verdict %q", slot, t.Verdict)
			}
			r.add(item)
		}
	}
	for id := range records {
		if !sessions[id] {
			return r, fmt.Errorf("review for unknown session %s", id)
		}
	}
	r.MetTarget = r.meetsTarget()
	r.Median = r.medians()
	return r, nil
}

func checkTrial(t *audited, logDir string, replay bool) error {
	if t.Repeat < 1 || !filepath.IsLocal(t.Scenario) || filepath.Base(t.Scenario) != t.Scenario {
		return fmt.Errorf("invalid trial")
	}
	var id int
	if _, err := fmt.Sscanf(t.Scenario, "%03d-", &id); err != nil {
		return err
	}
	var spec struct {
		Fixture string
		Skills  struct {
			Required, Conditional, Optional []string
			NotExpected                     []string `json:"not_expected"`
		}
	}
	dir := filepath.Join("scenarios", t.Scenario)
	digest, err := rubric.Fingerprint(dir)
	if err != nil {
		return err
	}
	if t.Rubric != digest {
		return fmt.Errorf("rubric fingerprint missing or changed; use the original evaluation revision")
	}
	if err := loadJSON(filepath.Join(dir, "scenario.json"), &spec); err != nil {
		return err
	}
	key := fmt.Sprintf("%03d-%d", id, t.Repeat)
	e := Evidence{
		ID: id, Repeat: t.Repeat, Scenario: t.Scenario, Session: t.Session, Fixture: spec.Fixture,
		Required: spec.Skills.Required, Conditional: spec.Skills.Conditional, Optional: spec.Skills.Optional, NotExpected: spec.Skills.NotExpected,
		Transcript: filepath.Join(logDir, key+".jsonl"),
		Sandbox:    filepath.Join(root, fmt.Sprintf("%s-%s-%s", filepath.Base(spec.Fixture), t.Run, key)),
	}
	if err := readTrace(&e); err != nil {
		return err
	}
	var loaded []string
	for _, ev := range e.Events {
		if ev.Tool == "skill" && ev.Status == "completed" && !slices.Contains(loaded, ev.Skill) {
			loaded = append(loaded, ev.Skill)
		}
	}
	if !slices.Equal(t.Loaded, loaded) {
		return fmt.Errorf("recorded skill loads differ from transcript")
	}
	t.Conditional = e.Conditional
	t.Optional = e.Optional
	t.Checks = append(conditionalChecks(e), executionChecks(e)...)
	t.Checks = append(t.Checks, repeatChecks(e.Events)...)
	if replay {
		t.Checks = append(t.Checks, outcomeChecks(e)...)
		t.Checks = append(t.Checks, inventoryChecks(e)...)
	} else if outcomeTarget(e.ID) != "" {
		t.Checks = append(t.Checks, Check{"behavior:replay", Review, "replay disabled; supply independent behavior evidence for all applicable probes"})
	}
	for _, c := range t.Checks {
		if strings.TrimSpace(c.Name) == "" || strings.TrimSpace(c.Evidence) == "" || !validStatus(c.Status) {
			return fmt.Errorf("invalid check %+v", c)
		}
	}
	return t.grade(e)
}

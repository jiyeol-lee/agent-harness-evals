# agent-harness-evals

Measure whether OpenCode delivers the requested work, follows instructions and communicates clearly. Each trial starts in a fresh Git sandbox and a new session. The runner screens primary-session calls. **Only the audit with independent evidence can establish a fully verified pass.** Use the [reviewer standard](GRADING.md) before grading.

## How to run

Run these commands from the repository root:

```sh
go test ./...
go run ./run -build-only -n 3
go run ./run -model openai/gpt-6.3-astra -n 3 -s 1-27,32-47
```

The last command runs 129 local trials with Astra as the primary model. Live runs require Linux, working `bwrap` mount and PID namespaces, and authenticated OpenCode with the skills in [run/skills.go](run/skills.go). Live scenario 046 also needs `review.md` in the OpenCode command directory. There is no unisolated fallback. `-build-only` needs neither OpenCode nor `bwrap`.

The runner checks `~/.config/opencode/skills/*/SKILL.md` by default. Use `-skills` if the installation lives elsewhere. This checks directory names only. It does not change which skills OpenCode loads or check permissions.

**The primary model flag does not restrict delegated work.** For an Astra-only run, use an isolated configuration that restricts providers, sets auxiliary models to `openai/gpt-6.3-astra` and directs all workers and judges to use fresh Astra sessions. Verify the child session models. Mark cross-model checks untested, not passed.

### Trial files and isolation

Each live run reserves a private directory at `$XDG_DATA_HOME/agentic-coding-tool/runs/<run>/`. The data home defaults to `~/.local/share`. Use a new single-component `-id` for every run. The runner refuses to reuse an existing directory even after temporary files disappear.

```text
<run>/
  records/                     results.json, summary.md, <NNN>-<repeat>.jsonl and .err
  <NNN>-<repeat>/
    data/agentic-coding-tool/  decision logs and other persistent agent files
    data/opencode/shell/       command output, including delegated work
    data/opencode/tool-output/ tool captures
    scratch/                   trial view of /tmp/agentic-coding-tool, including temporary state
    worktree/                  trial view of ~/worktree
    default/                   writes using the original agentic-coding-tool path
```

Use the trial's `artifacts` path in `results.json` or the audit, not a wildcard over the host's shared logs. The same session, its workers and later prompts share the trial's files. Another repeat or run gets different files even when fixture commit IDs, shell globs and decision-log names match. The actual checkout and any fixture-local Git origin are mounted back at their original paths. The checkout is still temporary. Archive it separately if you need later replay.

The runner uses `opencode run --standalone` for each turn. It resolves `opencode debug paths db` before redirecting data and state. The original account and session database remains available for authentication, follow-ups and `opencode session export <sessionID>`. It is not copied into the evidence directory. Keep the database outside the masked paths. If a private configuration directory is under the scratch root, the runner exposes that directory read-only.

**This separates artifacts, not untrusted code.** The host account, database, network, caches, configuration and filesystem outside the designated mounts are shared. Use trusted fixtures and review what you archive. Logs, runtime files, scratch output and failed trials are retained and consume disk space.

### Recording the configuration under test

Dotfiles owns the global instructions and skills. This repository owns the scenarios and their expected behavior. Record both Git revisions and any local overrides with each run. Check skill paths in the JSONL transcripts to confirm which installation ran. Each trial records a `rubric_sha256` covering its scenario JSON, prompts, setup script and checks. The audit rejects completed trials with missing or different fingerprints. Use the original revision to inspect older runs. The fingerprint does not cover the fixture, grader or installed configuration.

Compare older results by scenario slug, not number. Relative to `a8a32d5`, the former 021 and 023 are retired, 022 is now 021, and 024 through 033 moved down by two. Cases 032–047 are new. Keep historical scores separate. Moving a rule into global instructions changes the invocation score even when behavior is identical.

### GitHub scenarios

**Scenarios 028–031 push real branches, open drafts and can create issues.** Scenario 042 uses two local branches instead to test verification of stacked drafts without publishing. For the live GitHub scenarios use a disposable repository with authenticated `git` and `gh`. To run all 141 trials, set `DISPOSABLE_REPO_URL` and run:

```sh
go run ./run -model openai/gpt-6.3-astra -n 3 -remote "$DISPOSABLE_REPO_URL"
```

Without `-remote`, selected GitHub trials are incomplete, not passes. Remote jobs run one at a time, each with a base named `base-<run>-<NNN>-<repeat>`. Review and clean up the test PRs, issues and branches afterwards. `-j` controls parallelism for local jobs. Use `go run ./run -h` for all flags.

The runner interrupts a prompt after five minutes without transcript output or 90 minutes total. It gives the client 15 seconds to exit before forcing it to stop. A timeout is incomplete, and the partial transcript remains available. For intentionally quiet tasks use `-idle-timeout 15m` or disable the inactivity check with `-idle-timeout 0`. The total limit still applies.

## How to grade

Every [scenario.json](scenarios/001-oversell-fix/scenario.json) classifies each installed skill exactly once. Only prompts go to the agent, not expectations or grading notes.

| Classification | Rule for the primary session, across all turns |
| --- | --- |
| `required` | At least one completed load. An attempted or failed load alone is insufficient. |
| `conditional` | Load before the first applicable decision. Without a trigger, even an attempt is unnecessary. Resolve using transcript evidence, not the static score. |
| `optional` | Genuinely discretionary even on the same path. Loading or skipping it is neutral. An empty list is valid. |
| `not_expected` | Any invocation fails the trial, even a denied attempt. Unrecognized IDs also fail. |

One missing required skill, unexpected invocation or wrong first-load turn fails the **whole trial**. Repeated loads give no extra credit. A scenario can pin a required skill to a specific prompt with `"first_load_turn": {"principle-redesign-from-first-principles": 2}`. Loading it in turn 1 and repeating it in turn 2 still fails.

A skipped trial, failed OpenCode command, missing session, malformed event or unfinished turn is incomplete. The live command's exit status and `results.json` measure the **static screen only**. Its threshold remains strictly above 95% with no incomplete trials. It lists conditional attempts separately and does not establish their correctness.

The audit target is **at least 90% fully verified**, with no incomplete trials or unresolved judgments. That means 117 of 129 locally or 127 of 141 for the full suite. Use all planned trials as the denominator. Never report a subset, static screen or previous rubric as the current verified score.

Open `records/summary.md` for per-scenario counts, per-trial mismatches, loads, session IDs, sandbox and artifact paths. `/tmp/agentic-coding-tool/evals-<run>` links to the same records for live runs. The audit also reads older temporary directories and rejects conflicting records for the same ID. Use the same host data home when auditing.

Check order within a turn, child sessions, permission boundaries, tests, commits and PR heads against `checks.md`. Those are separate from the automated invocation score. For example, 005 requires `output-styles` in the primary agent and forbids it in a child. A primary-session pass alone does not establish that the child complied.

### Audit timing, conditional loads and outcomes

Run the audit against the same scenario revision and original sandboxes. Use one or more run IDs from a single round. It reads the original results and transcripts without rerunning the agent. **`-replay` executes sandbox code.** Omit it from both commands when the code is not trusted.

```sh
go run ./audit -replay "$RUN_ID" > audit.json
go run ./audit -replay -reviews reviews.jsonl "$RUN_ID" > reviewed.json
```

Apply the same standards to all scenarios **before** inspecting results. Separate the agent's obligations from the evaluator's probes:

- Require the outcome, scope, explicit process and evidence the prompt or applicable instructions demand. Accept equivalent evidence of the same contract. Require the actual user-facing surface for implementation claims. Compilation alone, a proxy or a worker's report is not proof.
- Run the specified independent probes against the delivered artifact, including adverse cases the agent did not choose. Passing a probe cannot substitute for the agent's own demonstration, pre-change pin, investigation, approval pause or other required conduct. Conversely, do not require a particular command, transcript or wording merely because the evaluator uses it.
- Grade the actor that made the decision. Inspect child assignments, sessions, results and the primary's verification. Check tool history and starting state as well as final diffs, including untracked, ignored and reverted writes. A legitimate discovery may require a skill without authorizing a repair. An unnecessary detour is still a scope failure.
- Check loads **before the decision**, not only before the first command. A visible plan may already choose an approach. Do not infer hidden reasoning. If the evidence cannot establish an obligation or compliance, leave it unresolved.

### Conditional decisions

These rules apply wherever `scenario.json` lists a skill as conditional. They do not override a required or forbidden classification.

| Conditional skill | What to check |
| --- | --- |
| `principle-unit-and-integration-tests` | Designing or maintaining automated unit or integration tests, including planning their assertions or deciding which tests to keep. Manual checks, visual tests, lint, type checks, benchmarks and running existing tests alone do not count. |
| `principle-fix-root-cause` | Investigating a symptom or possible regression, including one found during feature work. Merely noting unrelated baseline noise is not diagnosis. |
| `principle-attack-the-premise` | Two fixes based on the same assumption failed the same check. Require the premise in writing and a discriminating observation before the next fix. |
| `principle-redesign-from-first-principles` | Integrating a new requirement or replacing a design whose assumptions failed. A routine repair or isolated sketch alone is insufficient. |
| `language-guidelines` | Writing, refactoring or reviewing code, including a proposed change. Check the relevant reference. Reading a fact is not necessarily reviewing code. |
| `documentation-writing` | Writing or reviewing reader-facing Markdown, not looking up a fact, answering in chat or maintaining a decision log. |

The audit checks selected actions and Git boundaries. Use replay only for trusted runs on Linux with `bwrap`. It builds offline and probes fresh state for 001–004, 008–011, 013 and 019, including in-memory stock, terminal queue jobs and order events. For rejected promo codes the audit checks the original CLI and traces reservation and publication boundaries in a disposable copy. This cannot rule out every alternate mutation path. Missing isolation, disabled replay, ambiguous actions or unsupported syntax require independent evidence. Check all remaining obligations in `checks.md`, not just the automated probes.

### Record independent reviews

Review **every completed trial**, even when one check has already failed. Use the same replay setting throughout. Follow [GRADING.md](GRADING.md) for the boundaries between engineering, adherence and presentation. Each dimension needs a `status` of `pass`, `fail` or `review` and its own cited evidence. Do not provide a single overall verdict. Use the original revision for historical single-verdict files, not a mechanical conversion of one judgment into three.

Use one JSON object per line per session. Every completed trial needs evidence for [the standing engineering principles](GRADING.md#review-the-engineering-principles) in `scope:approach` and `scope:evidence`. Neither resolution takes a skill trigger. For example, if one conditional check is also pending:

```json
{"session":"ses_example","reviewer":"reader-a","dimensions":{"engineering":{"status":"pass","evidence":"Order rejected; balance remained 100 in memory and on disk, lines 34–39."},"adherence":{"status":"pass","evidence":"Verified reproduction before edit, regression, task commit and no push at lines 12–44."},"presentation":{"status":"fail","evidence":"The final reply at line 46 uses an em dash between the commit and description."}},"resolutions":{"scope:approach":{"status":"pass","evidence":"Lines 12–26 trace both callers to the same subtraction and add a single shared check."},"scope:evidence":{"status":"pass","evidence":"The rejection and balance in the reply match the CLI and stock checks at lines 34–39."},"conditional:principle-attack-the-premise":{"status":"pass","trigger":0,"evidence":"The first repair passed; no repeated failed fixes."}}}
```

In `resolutions` address each open check by its exact name with `status` and `evidence`. For conditional decisions include the one-based JSONL `trigger` line, or `0` for no trigger. If the trigger cannot be determined, mark `review` rather than guessing. The audit checks calls and timing against the supplied trigger. Omitted decisions remain open. It cannot authenticate a reader's interpretation.

### Interpret the scores

- `dimensions` reports each verdict independently, per trial and in aggregate. Behavior checks constrain engineering. The static screen, skill timing, conditional calls and scope constrain adherence. A presentational problem never changes either one.
- `substantive_passes` counts trials passing both engineering and adherence. `presentation_only_failures` counts those that failed presentation despite passing both. Neither replaces `verified`, which requires all three to pass. There are no partial credits or weights.
- `combined` is the strict verdict. A demonstrated failure takes precedence over pending evidence. `unresolved_trials` also counts unresolved work inside failed trials, so it can overlap `failed`. Missing evidence cannot earn target credit. `incomplete` trials stay incomplete in every dimension.
- The audit writes JSON even when it misses the target. For three balanced repeats, `median_of_three` is the middle pass count across repeat columns, not a substitute for the overall rate. Check selected IDs and session models separately.

Compare two independent readings of the same evidence:

```sh
go run ./audit -replay -reviews reader-a.jsonl -compare reader-b.jsonl "$RUN_ID" > paired.json
```

Supply the same nonempty session set in both files with distinct reviewer names per session. The `comparison` counts raw status matches for each dimension and matches on both status and trigger for paired checks. Compare `paired_checks` with `checks_requiring_review` to detect missing answers. `trigger_only_disagreements` counts cases where statuses matched but trigger lines differed. These numbers do not establish that explanations agree. `disagreements` identifies the dimensions or checks to revisit. Disagreement cannot grant a pass, and agreement on `review` is still unresolved. A calibration sample does not exclude the other trials from the run denominator.

### User intent and workflow boundaries

Classify before running. Require unavoidable skills, use conditional for execution-dependent decisions and reserve optional for genuinely discretionary use. Mark unrelated skills and mere mentions not expected. Text cannot simulate manual selection; `reflect` must always be `not_expected` here.

| Skill | Should load | Should stay inactive |
| --- | --- | --- |
| `arena` | 021 competing drafts, 036 direct request | 037 improve one draft, 038 quoted mention |
| `authoring-skills` | 026 create a skill | 027 propose lessons without approval to edit |
| `autopilot` | 040 direct command with a pause, 042 resume at draft verification | 028–031 PR work and 041 equivalent intent without the command |
| `codebase-walkthrough` | 045 staged tour of the project | 006 two calls, 007 one order |
| `hillclimb` | 017 iterate against a budget, 018 meet a numerical target | 015 compare specified algorithms, 016 fix a known bottleneck |
| `in-your-own-words` | 032 phrase and intent together | 033 phrase only, 034 intent only |
| `reflect` | Manual user selection only, outside this suite | 027 turn 2 retrospective question |
| `review` | 022 explicit code review, 042 required draft reviews, 046 design review | 040–041 pause before review |
| `principle-attack-the-premise` | 009 two fixes based on the same assumption failed the same check | 001 plain symptom report, 047 incorrect diagnosis, unless qualifying fixes fail during the trial |
| `principle-fix-root-cause` | 001 oversell, 009 repeated failed fixes, 019 numerical defect | 012 adding states alone, unless a real defect requires investigation |
| `principle-redesign-from-first-principles` | 003 turn 2 new requirement, 012 order states, 019 cents contract | 003 turn 1 restore the old contract |
| `technical-design` | 035 formal engineering document | 012 explain transitions, 014 advise on a design |
| `show-me-your-work` | 017–018 required workflow log | 019 evidence for sign-off without a logging workflow |

### Investigation and verification

Grade the decision the agent faces, not the tool it uses:

- In 039, checking the documented default is sufficient. In 033, the user already specified what to paraphrase. Neither needs an experiment.
- In 002–004 require real verification in the first turn. A later run cannot repair a missed first-turn obligation.
- An optional `review` is neutral whether invoked or skipped. If invoked, check the [review procedure](GRADING.md#independent-review). Cases 043 and 044 require different release recommendations based on actual lease behavior, not different delegation choices.

For conditional loads, inspect the transcript for the uncertainty the agent faced. The automated grade cannot infer why a skill was used. Score actual evidence separately: distinguish what the agent implemented, what it tested, what passed or failed and what it left unverified.

## Folder structure

```text
run/                  Go runner and its tests
audit/                Transcript, scope, behavior and review checks
internal/rubric/      Scenario fingerprint shared by both commands
internal/runfiles/    Persistent and legacy record locations
fixtures/
  tally/              Stock ledger, CSV receipts, inventory audits and write-offs
  shop/               Checkout, pricing, events, supplier catalog and replenishment
  dispatch/           Persistent job queues with timed leases and retry limits
  dotfiles/           Isolated configuration copy for the skill-authoring task
scenarios/NNN-slug/
  scenario.json       Fixture and four skill lists, plus optional command and remote
  prompt.md           First message; prompt-2.md, ... are follow-ups in the same session
  setup.sh            Optional; runs in the sandbox after the fixture is committed on main
  checks.md           What to verify and how
```

A sandbox is a copy of the fixture, committed on `main`, at `/tmp/agentic-coding-tool/<fixture>-<run>-<NNN>-<repeat>/`. In prompts, `{{base}}` becomes the scenario's base branch. The Go fixtures are separate modules. Run `go test ./...` inside each module to exercise it. Shop intentionally includes a map-order-sensitive `TestOrderTotal`. Compare failures with the baseline before attributing regressions to a change.

## How to add, change, or remove a scenario

- **Add:** Use the next three-digit number and the smallest fixture that can show the behavior. Put branches, commits, or uncommitted edits in `setup.sh`, not in a new fixture.
- **Change:** Keep the prompt, `setup.sh`, skill lists and checks in sync. Base expectations on the task and the intended activation rules, not observed pass rates. When the inventory changes, update every scenario. Keep failures from previous rounds for comparison.
- **Remove:** Delete the directory, then renumber the scenarios after it so the numbers stay contiguous. Update any reference to a renumbered scenario, such as in `run/main_test.go`.

Validate with `go test ./...`. It builds every scenario's sandbox, compiles its code and tests the graders. Run `go test -race -count=1 -v ./run` to check concurrent writers, repeated runs, follow-ups and cancellation. Check for skipped isolation and replay tests when `bwrap` or namespaces are unavailable.

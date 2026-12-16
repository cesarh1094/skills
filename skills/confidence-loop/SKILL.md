---
name: confidence-loop
description: Review work against fixed acceptance criteria. Use for confidence scores, independent review rounds, rescoring after fixes, or a confidence loop on code, PR stacks, prototypes, plans, docs or diagrams.
argument-hint: "[target] [--rounds N | --until-clean] [--boat] [--push] [--smoke]"
---

You orchestrate the review. Fresh reviewers discover problems. You verify the evidence and decide which reports describe the same defect. The [scorer](score.py) computes readiness. Reviewer opinions provide context only.

## 1. Freeze the baseline

- **Resume first.** Look in `~/.local/state/confidence-loop/<repo>-<target>/`. Read `state.md` and the last round before starting work. Continue the same review at its last unfinished step. Preserve earlier histories, including pre-scorer reviews. Start a separate baseline for a new goal.
- **Choose the mode.** Score, rescore and review-only requests mean one review with no edits. A fix loop allows up to three rounds by default. An explicit count is a ceiling. `--until-clean` allows up to eight rounds. Stop as soon as the acceptance criteria pass unless the user explicitly requested further work.
- **Pin the work.** Use [targets.md](targets.md) for the target's checks, source versions, comparison and delivery rules. Include each PR as an independent target. Record the goal, exclusions, applicable project rules, required behavior, exact checks, tools, runtime, evidence and any agreed minimum. Include a small fixed set of [regression checks](regression.md) when relevant.
- **Pin the reviewers.** Use [dispatch.md](dispatch.md) to resolve models, settings and assignments, including any requested subagents. Record the actual setup for comparison.
- **Show the baseline** before review. Include targets and versions, required evidence, reviewers, point deductions and reasons for overrides, any minimum and the round limit. Use [scoring.md](scoring.md) to freeze the version. Resolve ambiguous requirements first.

Done when each required criterion has a reproducible check or explicit evidence standard, and the version has a baseline ID.

## 2. Collect independent evidence

1. Check the current base and head of every target. Save check results under the matching revision. Run shared checks once. Give each reviewer isolated resources for their own checks. Follow repository safety rules. Use synthetic inputs and fake external side effects. Redact credentials, private data and environment values.
2. Build one self-contained [brief](brief.md) from the frozen criteria, current sources, revision changes and clean evidence. Keep prior judgments private. Include the exact same core checks every round. Send it to fresh reviewers in parallel using [dispatch.md](dispatch.md).
3. Record the round, revisions, baseline ID, task IDs, actual reviewers, outstanding work and evidence paths in `state.md`. Update on every transition. Save each report separately. If a required reviewer is unavailable, finish independent work and retain completed results. Resume only missing work on that revision.

Done when every required check and reviewer has a result or an explicit reason for missing evidence.

## 3. Verify and score

- Apply [regression.md](regression.md) to every finding and previously protected behavior. Verify claims yourself. Record verdicts, scope, stable defect IDs and severity reasons in the round's triage file. Alert the user immediately to serious verified risks outside scope and list them separately in the final report. Preserve the original acceptance decision for those risks.
- Follow [scoring.md](scoring.md) for every round. Run the scorer on the adjudicated evidence. Correct invalid input before reporting a number. Explain each change in points. Keep the original scores and any comparisons with updated evidence separate.
- Report readiness first, then correctness, strength of evidence and progress since the last revision. Name the remaining blockers and any change in review depth. A low reviewer score is a reason to inspect its evidence.

Done when every report is accounted for, every deduction has evidence and each target has a saved decision.

## 4. Follow the decision

- **Accepted** — stop. Leave minor findings for follow-up unless explicitly requested. A passing review never authorizes a merge.
- **Incomplete** — preserve the revision and report the missing checks or reviewers. Resume that round when available. A blocked target can also have incomplete evidence.
- **Stop** — in review mode, at the round ceiling, or after two unsuccessful fixes for the same blocker, give the evidence and a proposed next step. Get an extension before making changes that need another round. Count only completed fix attempts against the same defect.
- **Fix** — only in an authorized fix loop with a round left. Address verified in-scope blockers. If only a minimum score prevents acceptance, propose the smallest change and respect the user's limits on minor fixes. Preserve project tests and add focused protection. For a named fixer, send only approved items and verify the returned diff yourself.
- **Verify the revision** — run the affected checks, all frozen protections and required project checks. Save the diff, test results and remaining risks. Use a fresh review after behavior or test changes. For mechanical changes only, prove equivalence directly and record which reviews carry over and why. Report the exact revision each reviewer saw.

Repeat from step 2 only when another review is required and within the limit.

## 5. Close the loop

Write `report.md` with a short decision per target, checks and evidence paths, finding history, changes and remaining risks. Link each round's diff and decision. Report unexpected side effects, external blockers and unverified areas. Include push and merge state for PRs. Keep score history in local records unless the project requires publication.

Remove only temporary resources created by the loop, using their owning tools. Preserve the history and any resources needed to resume an incomplete round. Push only when explicitly authorized. Never merge or bypass approvals without authorization.

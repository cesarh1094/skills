# Fresh reviewer brief

Create a new standalone brief every round. Fill all placeholders except the reviewer's results. Include only the relevant target instructions. Give each reviewer the same criteria and evidence, with their own assignment and resource details. Remove earlier scores, findings, identities, conclusions and links to prior reviews from all supplied material, including PR text and logs. Keep the frozen checks even if the last round passed.

## Copy from here

# Independent review of <target> at <revision>

Verify <assignment> against <goal and exclusions>. Use <pinned source revisions, base and head per target, prior revision for comparison, current diff and sanitized PR text>. Confirm each revision before testing. Report any mismatch.

**Acceptance criteria** — <criteria and proof standards per target, project rules, conventions, runtime versions, fixed checks and expected failures>.

**Evidence** — <current revision's shared results, locations, limits, checks reserved for the orchestrator>. Run <isolated commands and deliberate changes> using <resources>. Review the full goal, inspect edits since the previous revision and explore additional risks independently. Name the paths sampled and anything skipped.

**Boundaries** — <project safety rules and permitted actions>. Use synthetic data, isolated resources and fake external services. Keep credentials private. Use only supplied review material and authorized sources. Restore temporary changes and leave the reviewed files clean. Submit findings to the orchestrator. Only coordinate subagents explicitly assigned in this brief.

## Evaluate

- For code, trace user-visible outcomes, error handling, data integrity, concurrent operations, interfaces, safety and runtime compatibility. Verify claims against the code and relevant configuration. Identify redundant complexity and classify changed tests by the behavior they protect. Before recommending removal, name a remaining check that catches the same failure.
- For each fixed experiment, run the original check, introduce the specified fault in isolation, observe the expected failure, restore and verify. Record exploratory checks separately. For UI changes, compare the same scenarios and viewports before and after when available.
- For prototypes, answer the stated question and identify limits on the conclusion.
- For plans, docs and diagrams, map the sources before reading the artifact. Compare claims, dependencies, omitted steps and boundaries. Run specified generation or inventory checks. Inspect the rendered result against the source for visual work.
- For a stack, evaluate each PR at its own head against its base. Identify what first introduced a defect, where it remains, and whether each PR can ship independently.

## Return

Start with `Round <N> @ <revision>`. Give one `### CONFIDENCE <target ID>: <0-100>` per target with your independent judgment and rationale. Include each of the following.

- **Findings** — numbered claims, affected targets, precise locations, demonstrated impact, expected and actual behavior, evidence and smallest suggested fix. Critical means severe harm or irreversible loss, major means a core requirement fails, minor means limited impact and advisory means preference.
- **Test audit** — fixed and exploratory checks, observed failures, lost protections, gaps and suggested changes. Separate setup failures from executed tests.
- **Evidence** — commands, results, revision IDs and source references for each criterion.
- **Limits** — what you could not check, where evidence is weak and any out-of-scope risks. Flag serious risks immediately.
- **Delegation** — if assigned, list actual agents, models, roles, results and missing reports.

Save your report at <assigned path> when accessible and return it to the orchestrator.

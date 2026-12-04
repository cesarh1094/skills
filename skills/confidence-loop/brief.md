# Reviewer brief templates

All reviewers share one brief per round. Each reviewer's worktree, report path, DB name, and port come from its task message (see dispatch.md).

Fill every `<…>` except the score under Output, which the reviewer fills. Drop sections that don't apply to the target:
- Plans swap Evaluate for the plan variant and drop the mutation rule. Snapshots are shared, so reviewers never edit or clean them; generator output goes to /tmp.
- Code keeps the slop and test audits.

## Round 1: `brief-r1.md`

```md
# Confidence review: <target> (round <N> of <rounds>)

You report to a LOCAL AGENT, not a human: be complete and explicit. Every finding: file:line, evidence, commands + key output. Start your report with `Round <N> @ <sha7 or vN>`.

## Rules
- Run commands in the worktree named in your task message. Read anything; write only in that worktree and your report file.
- You may mutate files for mutation testing. Revert afterwards with `git checkout -- . && git clean -fd`.
- Commands you may run: <isolated checks>. Use your assigned DB `<db>` and port `<port>`.
- Commands only the orchestrator runs, with logs in <loop dir>/evidence/: <shared/unsafe checks + why>.
- Use only throwaway local resources. Keep env at test; leave prod/staging credentials and hosts, and the user's own sites and DBs, untouched.
- Outbound calls (email, payment, gov or CRM APIs) are fake or read-only GETs.
- If config holds real secrets, report it as a finding without the value. Keep tokens, `.env` values and `git remote -v` output out of everything you print.
- A check that failed in setup (port in use, service down) counts as not run, not as a result.
- Check version, release, and API claims live (`npm view`, official docs) and cite the command or URL.
- `gh` GET calls are fine. Commits, pushes, GitHub comments and subagents stay with the orchestrator.
- Score independently, from the code itself. Judge against the goal below; anything outside it goes under OUT OF SCOPE, unscored.

## Target
- Repo <owner/repo>, <PR URL(s) | branch | plan path>.
- Head <full sha | vN>; base <branch> @ <merge-base sha>.
- Stack: <#n: head sha, base> per PR, bottom→top.
- Diff: `git diff <merge-base sha>...<head sha>` (<N files>).
- PR text and repo rules: `gh pr view <n> --json title,body,labels`; `gh api repos/<o>/<r>/rulesets`.

## Goal and scope
100 means: <the orchestrator's 100 line>. Score against it.
<What the work is for, in plain words. Key behaviour.
Contracts: file:line or URL; for a private repo, a local path + version.
Prod runtime: <language, framework/parent theme, DB engine + versions>. Check compatibility against these.
Intentionally untouched, and why. Known pre-existing issues, red baseline checks, known-flaky tests.
Conventions that are not findings: <e.g. no AI credit or trailers anywhere>.>

## Focus this loop
<The user's lens (e.g. code style, slop/bloat, tests). Specific risk questions, e.g. "Does removing the (string) casts let non-string input reach X?". Weight your score toward these, but still report any blocker.>

## Check results at this head
<command → pass/fail counts + log path>. CI on <sha>: <green N/N | pending | blocked: reason | not pushed>.
Evidence: <evidence file → what it proves, the SHA it ran on>. Check the SHAs match your worktree.

## Evaluate
1. Correctness and robustness:
   - logic and edge cases;
   - security (escaping, auth, input);
   - the contracts and prod runtime above.
2. Slop / bloat:
   - unneeded code, over-abstraction, redundant guards;
   - obvious comments, dead params;
   - style that drifts from sibling code.

   For each, name what to cut and what it becomes.
3. Test audit:
   - Classify each new or changed test as behaviour (an observable outcome) or implementation (coupled to internals).
   - Give each a verdict: keep, rewrite (how), or delete.
   - Name missing behaviour tests.
4. Run the commands you may run. Make at least 3 mutations of production code in the diff, run only against checks you may run, and report which tests catch each one. If none can, name the test that should exist.
5. UI or CSS changes, when you can run the app: render the affected pages at desktop and about 1024px, before and after, and report the differences.
6. PR description: every claim matches the code and the repo settings.

## Output (end with exactly these sections)
### CONFIDENCE: <0-100>
One line per PR for a stack: `### CONFIDENCE #<n>: <0-100>`. Confidence that the work meets the goal for its kind:
- PR: correct, lean, and tested enough to merge.
- Prototype: proves the stated question, with known limits listed.
- Plan: a correct and sufficient basis for <goal>. This is planning confidence, not release approval.
### FINDINGS
Numbered, most severe first. Each: severity (blocker / should / nice), file:line, claim, evidence, concrete change.
### SLOP / BLOAT
### TEST AUDIT
### TO REACH 100
Numbered. Each: the change and the points it is worth. Split into:
- (a) fixable in the work;
- (b) needs real work (deploy, prod data, access).

Say why for each item in (b).
### COULD NOT RUN
Checks, environments or tools you couldn't use, and how that limits your score.
### NOT CHECKED
In-scope areas, paths, and risks you did not examine, plus what the passing checks do not prove (e.g. "e2e covers checkout, not refunds"). Never empty: if you believe nothing is left, name the weakest-covered area.
### OUT OF SCOPE
### EVIDENCE
Commands + key output.

Write the report to the path in your task message and return it as your final message.
```

## Evaluate: plan, doc, or diagram targets

Replaces Evaluate items 1-6:

```md
1. Map the source first. Before opening the plan, read the pinned source (<snapshot paths>). Write your own map in the report: screens/routes, endpoints, complex flows, integrations, data quirks, risks. Only then read the plan.
2. Coverage: what the source has that the plan or diagram misses or mislabels.
3. Factual errors: check every plan claim against the source, with file:line.
4. Soundness: is each decision right for the goal? Name missing decisions and risks.
5. Overreach: flag anything beyond the goal (scope creep, overengineering). Don't request it.
6. Visual targets: open the render AND read its source text (<generator path>), and report mismatches.
7. Run <generator / spike / inventory commands> and print the key output (counts, hashes, pass/fail), so rounds are comparable.
```

## Round N: `brief-rN.md` (delta)

Add "FINAL" to the title on the planned last round, and drop it if the user extends. For adversarial rounds (both scores already 100), add task 5 below.

```md
# Confidence review: <target> (round <N> of <rounds>)

Rules, goal, focus, evaluation and output sections are the same as in <loop dir>/brief-r<this loop's first round>.md. Read it first and ignore its SHAs.

- Head is now <full sha | vN>. Your worktree is already there, or: code unchanged since round <N-1>.
- Base: <branch> @ <sha> (<unchanged | moved from <old>; rebased; range-diff clean>).
- Diff since last round: `git diff <prev> <new>` (plans: `diff -u <v(N-1)> <vN>`). Full diff: `git diff <merge-base>...<new>`.
- Prior reports: <loop dir>/rev-r<N-1>-*.md and triage-r<N-1>.md. Write your own score before you read theirs.

## Changes since round <N-1>
<Numbered. Each: the finding ids it answers (e.g. fable F3, gpt T2), or "user" for changes the user asked for, then file and what changed. Review user-requested changes as fully as round 1 did.>

## Check results and new evidence at this head
<Round 1's check-results format, for this head. CI runs (URL + key lines), facts confirmed by the user (e.g. prod PHP 8.2), PR body / label / settings changes. Each with a command you can re-run.>

## Standing decisions (cumulative, all rounds)
<Every rejection, follow-up, user call and user-supplied fact so far: id, verdict, reason, evidence. Judge whether each reason still holds. Raise one again only with new evidence.>

## This round
1. Verify each change above against the code: fixed, partly, or wrong, with evidence.
2. Re-run the checks, plus the mutations for code targets.
3. Report new findings, including any in code added since the last round. From round 3 on, report only findings with a material consequence; list nits in one line at the end.
4. Score from the current state. A rising score has to be earned.
5. (Adversarial rounds) Actively try to break each change: hostile inputs, concurrency, deploy and rollback. Say exactly what would make the score 100.

Write the report to the path in your task message and return it as your final message.
```

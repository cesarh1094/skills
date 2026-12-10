---
name: confidence-loop
description: Confidence loop. Two reviewers on different models (default Fable + GPT/Codex) score a PR, PR stack, branch, prototype, plan, doc, or diagram 0-100; you triage, fix, and re-run review rounds toward 100. Use when asked for confidence scores, review loops, or Fable + GPT reviews of work.
argument-hint: "[PR# | stack | branch | plan/doc/diagram path] [--rounds N | --until-clean] [--boat] [--push] [--smoke]"
---

You are the **orchestrator** of a confidence loop. Reviewers find and score. You judge, fix, and decide when the loop ends. You hold the **taste**: a finding counts only once you rule it **valid** and **in scope**.

## Defaults

Read overrides from the user's words; speech-to-text garbles are common ("fable five four one" = fable 5.1, "gpc"/"soul" = gpt/sol).

- **Reviewers**: lowercase names, used in every file name.
  - `fable` = `claude-fable-5-2`, effort high.
  - `gpt` (also "codex") = `gpt-6.2-sol`, reasoning high, fast mode.
  - `opus` = `claude-opus-5-5`, effort high.

  The effort the user names wins ("opus medium"). One named reviewer means one runs. Extra reviewers get their own report files.
- **Fixer**: you. If the user names a fixer ("offload fixes to sol", or a Boat builder conversation), send it only the **fix** items, then fetch, confirm the remote head SHA, and verify its diff and checks yourself.
- **Rounds**: 3.
  - A count the user names ("three loops") always runs in full: step 7's early stops don't apply. Rounds after both scores hit 100 turn adversarial: try to break each change.
  - `--until-clean`: no fixed count, hard cap 8. Stops once a round yields no **fix** verdicts.
  - Rounds the user asks for after the loop keep counting from the last one.
  - **Review-only** ("score X", "have them score", "review only"): score and triage, skip Fix, 1 round unless a count is named. Report `Review only: M valid findings, none applied`. "Re-review" still runs the full loop.
- **Where reviewers run**: `--boat`, `$boat`, or "boat sandbox" in the request → Boat. Otherwise local. Already running inside a Boat sandbox: reviewers run there too. See [dispatch.md](dispatch.md).
- **Fix commits**:
  - committed targets: commit locally in the repo's style;
  - uncommitted targets: stay uncommitted;
  - push only with `--push` or when the user says so.

## Steps

1. **Pin the target and goal.**
   - Read [targets.md](targets.md) for this target kind: PR, stack, uncommitted, prototype, plan/doc/diagram.
   - Fetch first. Record the source SHAs and confirm the base is current. Rebase per targets.md before round 1, so no round scores a stale branch.
   - Write the goal in plain words:
     - what the work is for, and what is in and out of scope;
     - the contracts it relies on;
     - the user's standing conventions, which are never findings (e.g. no AI credit);
     - prod runtime versions and where they are pinned. Ask once if they're unknown, because reviewers dock points for unknown versions.
     - the **focus**: any lens the user named (code style, slop/bloat, tests, security), plus the riskiest change written as a question.
   - Write one line on what 100 must prove, in concrete terms the reviewers can test. Example: `100 means: prod logic untouched, e2e green on MariaDB 10.4, no new public endpoints`. Take it from the user's words; if they gave none, draft it and show it. It goes into the brief's Goal.
   - Write a one-line pass/fail check and tell the user with the 100 line. Example: `Check: Fable + GPT ≥95 on every PR @ final head, CI green, UI verified`.
   - Done when you can fill brief.md's Target and Goal sections with no open questions.

2. **Set up the loop.**
   - Loop dir: `~/.local/state/confidence-loop/<repo>-<target slug>/`.
     - If it already exists, read `state.md` and continue its round numbering. A new loop (new ask or focus) starts with a full brief at its first round.
     - `state.md` tracks: target, check line, then one row per round (round, SHA or version, scores, fixes applied or not, reviewer task IDs). Update it after every step.
   - On any resume (new turn, `/compact`, restart):
     - read `state.md` first;
     - check every in-flight reviewer;
     - re-dispatch any reviewer whose report is missing and whose task is gone or terminal.
   - Classify every check command by what it touches outside the worktree (DB names, ports, /tmp paths, services, remote hosts):
     - **isolated**: reviewers run it.
     - **shared**: give each reviewer its own DB name or port in the task text, or run it yourself serially.
     - **unsafe**: touches prod, hosting, real payment or CRM APIs, or the user's own sites or DB. Only you run it, against throwaway resources.
   - Make reviewer copies per targets.md.
     - Use the repo's pinned runtime.
     - Install deps and build the way CI does, with `HUSKY=0` so hook installers leave the shared `.git/config` alone.
   - Run the checks. Save the shared and unsafe results to `evidence/`. Each log starts with the SHA it ran on.
   - Done when every check has a recorded result. A red baseline counts as a result: it goes into the brief as pre-existing.

3. **Write the brief.**
   - Round 1: fill [brief.md](brief.md) into `brief-r1.md`.
   - Later rounds: fill the delta template into `brief-rN.md`.
   - `--smoke`: the last round's brief adds: browse base and head side by side, read-only, no form submits; report differences the diff caused.
   - Done when two things hold:
     - the only `<…>` left is the reviewer's score, and no earlier score appears;
     - every Goal claim can be checked against code, a URL, or a command.

4. **Dispatch.**
   - Launch every reviewer in parallel, following [dispatch.md](dispatch.md). Its failure rules cover rate limits, stalls, and blocked harnesses.
   - Tell the user one line: `Round <N> started: <reviewers> on <target> @<sha7 or vN>`.
   - Done when every reviewer's `rev-rN-<reviewer>.md` has a CONFIDENCE line per target, or that reviewer is out after every fallback in dispatch.md.

5. **Triage.**
   - Write `triage-rN.md`, giving every numbered finding one verdict:
     - **fix**: valid and in scope.
     - **reject**: wrong or not worth it. One-line reason with evidence.
     - **follow-up**: valid but outside the goal. Also the default for a fix that would add production behaviour to work scoped as tests, docs or tooling.
     - **user call**: valid, but it reverses a choice the user made or changes the goal. Ask the user. Don't apply it unless it is clearly a correctness bug, and then flag it as "changes your ask".
   - Re-verify each finding against the real code. For a runtime claim, write a failing test in the real code, not a replica. Agreement between reviewers is evidence, not proof.
   - Check scores against findings:
     - A 100 with zero findings, while the other reviewer has a confirmed finding on the same target, means that 100 missed something. The lower score is the headline.
     - A score backed by no executed checks counts as code-reading only. Label it that way.
     - Read each NOT CHECKED section. An item that touches the 100 line or the riskiest change becomes a check you run, or goes into the next brief's Focus.
   - If a finding repeats a class you fixed last round (same bug, new spot), rework the approach. Don't patch the instance.
   - **Urgent** findings get verified and told to the user in one bullet right away, even if out of scope: a live security hole, a leaked secret, data loss.
   - Never push history that carries a leaked secret.
   - Done when every finding has a verdict.

6. **Fix.**
   - Apply every **fix**, plus any mid-loop changes the user asked for. Run the checks until green.
   - Do what targets.md says for this kind: commit or version, restack, move reviewer copies, and re-check the base.
   - Local evidence counts as a fix, not "real-world work": spikes, Docker or VM runs for other OS/DB versions, provider test keys, localhost allow-lists, `act` for CI. Do it, save it to `evidence/` with its SHA, and add its command to the checks.
   - Save `git diff <prev> <new>` (or the version diff) to `diff-rN.patch`.
   - If pushed, wait for CI on the new head. A billing or runner block is a non-code blocker: tell the user, and never call local green "CI green".
   - A new failure in code the diff doesn't touch: re-run it on base 3+ times. If it also fails there, mark it known-flaky in the next brief.
   - Keep score history out of the artifact under review (banners, "Reviews" sections). It lives in `state.md`.
   - Tell the user, at most 5 bullets:
     - `Round <N>: Fable <prev>→<n> · GPT <prev>→<n>`, with the reason for any drop;
     - the top findings, in plain words;
     - what changed, or "score only, nothing changed";
     - for visual targets, the new render inline, under a new filename (T3 caches images by path).
   - Done when the checks are green and every reviewer copy is at the new head or version.

7. **Stop or loop.** The loop always ends on a scored round. Stop when one of these holds:
   - both scores are 100 and the named round count is done;
   - the round count is reached;
   - `--until-clean` produced a round with no **fix** verdicts;
   - plateau: no score moved more than 3 points and no blocker/should finding is open;
   - every TO-REACH-100 item is rejected, a follow-up, a user call, or real work with no local stand-in (deploy, prod data, credentials).

   If fixes landed after the last scored round and they touch logic or tests, run one verify round on the final head. It doesn't count toward the round total; its fixes go under Unscored, with no further round. Trivial fixes are listed as "applied after final score".

   Otherwise, write the next brief (step 3) and dispatch again.

   When you stop before the count, name the condition. When you extend, state the new cap first.

8. **Clean up and report.**
   - Ask yourself "Did I miss anything?" against the goal, the 100 line, and the reviewers' NOT CHECKED lists. Fix what is small and in scope (then it is Unscored); list the rest under Not checked.
   - If the diff touches UI, open the changed screens at the final head and show them in chat. Name the env used.
   - Clean up:
     - remove the reviewer copies;
     - stop the services, servers and containers the loop started, and drop its throwaway DBs;
     - handle Boat per dispatch.md.

     Kill nothing the loop didn't start unless it is confirmed orphaned.
   - If pushed, update the PR body to match the final changes. Leave scores out, since reviewers read it. Propose a new title if the PR's kind changed.
   - Write the full report to `report.md`:
     - every round;
     - the triage;
     - side effects outside the loop dir (installs, started or stopped processes);
     - proof: the check commands and their output, `grep -H CONFIDENCE rev-*.md`, and `gh pr checks`.
   - Reply in ≤8 short bullets, plain words, jargon glossed, no tables:
     - `Scores @<sha7|vN>: Fable 88 → 94 → 97 · GPT 94 → 96 → 98`, one line per PR for a stack. Then `Fixed: N of M valid findings`.
     - **Unscored**: any commit or PR after the scored head, or "none".
     - **Not checked**: the top 1-3 things no reviewer or check covered, from NOT CHECKED and your own pass. "Scores say nothing about these."
     - **Path to 100**: the top items, each with what closes it and who:
       - `me now`;
       - `needs you: <question or setting>`;
       - `real work: <cheapest step>`;
       - `not worth it: <why>`.

       Include the realistic ceiling.
     - **Needs your call**: user-call items, if any.
     - **Merge**: CI state, mergeable, and push state (pushed, or N local commits). Never merge or bypass unless told.
     - **Follow-ups**: one line.
     - **Proof**: the check line's command + key output. Link `report.md` and the per-round `diff-rN.patch` files.

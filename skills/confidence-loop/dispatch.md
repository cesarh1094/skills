# Dispatching reviewers

## Pick the mode, per reviewer

First match wins:

- Already inside a Boat sandbox (`$BOAT_ID` is set) → `--boat` is already met. Never start a nested sandbox; pick from the last two lines. Boat's CI parity and disk rules still apply.
- `--boat` (or `$boat`) → Boat.
- Else, if `mcp__t3-code__delegate_task` exists → T3 Code.
- Else → Local CLI.

A user preference ("reviews on boat") applies to every reviewer that can run there. Each reviewer falls back on its own (see Failures).

Use a fresh reviewer conversation every round. A reviewer that keeps its own context anchors on its earlier score.

## Task text

Fill this per reviewer. It has the same shape in every mode:

> You are the `<reviewer>` reviewer, round <N>. Your worktree is `<path>`: cd there and run every command there. Your DB is `<db>` and your port is `<port>`. Read and follow `<loop dir>/brief-rN.md`. Write your report to `<loop dir>/rev-rN-<reviewer>.md` and return it as your final message.

Plan targets: replace the worktree sentence with "Source snapshots: `<loop dir>/src-*`, read-only."

## T3 Code

1. Call `orchestrator_capabilities` once per thread, before the first dispatch.
2. Call `delegate_task` once per reviewer with:
   - `role: "review"`
   - `isolation: "shared"`: the child starts in your checkout; the task text moves it into its own worktree.
   - `mode: "async"`
   - `title: "<target> r<N> <reviewer>"`
3. Set `target` per reviewer:
   - fable: `{providerInstanceId: "claudeAgent", model: "claude-fable-5-2", options: {effort: "high"}}`
   - opus: `{providerInstanceId: "claudeAgent", model: "claude-opus-5-5", options: {effort: "high"}}`
   - gpt: `{providerInstanceId: "codex", model: "gpt-6.2-sol", options: {reasoningEffort: "high", serviceTier: "priority"}}`. `priority` is fast mode.
4. Wait the way each result's `next` field says.
5. If a report file is missing, save the child's final message as the report.

Reviewers write into the loop dir. If your runtimeMode is narrower than full-access, use Local CLI.

## Local CLI

Run the commands in the background, then wait on all of them. Put each task text in a single-quoted shell variable (`TASK='You are the ...'`) and pass `"$TASK"`, so its backticks stay plain text.

```sh
# gpt
codex exec --enable fast_mode -m gpt-6.2-sol -c model_reasoning_effort=high -c 'mcp_servers={}' \
  -s danger-full-access --skip-git-repo-check --ephemeral \
  -C <wt-gpt> --add-dir <loop dir> -o <loop dir>/rev-rN-gpt.last.md "$TASK"

# fable (opus: --model claude-opus-5-5)
cd <wt-fable> && claude -p --model claude-fable-5-2 --effort high --dangerously-skip-permissions \
  --add-dir <loop dir> "$TASK" > <loop dir>/rev-rN-fable.last.md
```

If a reviewer didn't write its report file, rename its `.last.md` to `rev-rN-<reviewer>.md`.

## Boat

You drive Boat yourself with the `boat` skill. Sub-agents can't invoke it.

### Preflight (once)

- **Pushed head.** The repo must be in the Boat base environment and the head SHA must be pushed.
  - Repo missing from the base env: ask the user.
  - Head unpushed: ask once whether to push, otherwise use a local mode. Uncommitted target: local mode, unless the user OKs pushing the snapshot commit to a throwaway branch.
- **Probe each harness.** Send a tiny prompt to each one (claude, codex) and wait for "OK". A 403 or a proxy block means that reviewer falls back to a local mode.

### Sandbox

- **One sandbox for the whole loop.**
  - Reuse the sandbox that built the work, or one the user named. Never use an unrelated one.
  - Record its ID in `state.md`.
  - Extend its TTL to cover every round.
- **Worktrees.**
  - Each reviewer gets a worktree inside it: `git -C /home/user/<repo> worktree add /home/user/cl/<reviewer> <sha>`.
  - Stacks: still one worktree per reviewer, not one per PR.
  - Each round, move them with `checkout --detach <new sha>`.
- **Harness and model** for each reviewer:
  - fable: harness `claude`, model `claude-fable-5-2`
  - gpt: harness `codex`, model `gpt-6.2-sol`

  Always set effort high and fast mode explicitly (check `boat prompt --help`), because the harness defaults are low.
- **CI parity.** Match the `.github/workflows` toolchain before round 1: runtimes, DB service, and pinned tools such as `bun@x.y.z`. Put the versions used in the brief.
- **Inline everything local.** Sandboxes can't read local files, so inline the brief plus every loop-dir file it cites (`brief-r1.md`, prior reports, triage, `evidence/` excerpts). Point to sandbox paths, not local ones.
- **Run inside the sandbox.** Apps, DBs and e2e runs happen in the sandbox. Don't start Docker on the user's machine.

### Each round

- **Build the prompt.** Write it to a file with a heredoc or Python, never `sed`. Before submitting, check it is non-empty and contains the brief's first heading.
- **Submit timeouts.** If a submit times out, check whether it landed before resending.
- **Accept results carefully.** "Finished" status isn't proof. Accept a result only if it starts with `Round <N> @ <sha7>` and has a CONFIDENCE line. Save it to `<loop dir>/rev-rN-<reviewer>.md`.
- **Disk.** Before each round, run `df -h /home/user`. Above 80%, remove finished worktrees and run `docker system prune -f`.

### After the loop

- Stop the sandbox with a snapshot, so follow-up rounds can resume it.
- When the user says the work is merged or done, or says "free up":
  - stop the sandbox;
  - delete its snapshots;
  - delete the sandbox.

  Touch only this loop's sandbox.

## Failures

- **Rate or usage limit.**
  - Read the reset time.
  - If it is within 60 min: tell the user one line (`fable rate-limited; retrying at <time>`), then wait in the background and re-dispatch on the same SHA. Keep the loop going rather than ending your turn.
  - If it is longer: ask the user once. Either wait, or swap the reviewer (fable→opus, gpt→non-fast).
- **Other error, or a stall.** A stall means no file or log activity for 20 min (except `claude -p`, which logs nothing until done), or more than 60 min total (90 for stacks).
  - Cancel the reviewer and re-dispatch once in the same mode.
  - If it fails again, switch that reviewer to the next mode (Boat → T3 Code → Local CLI) and tell the user one line.
  - Drop a reviewer only when every mode has failed.
- **Watchers.** Don't trust a watcher's string match. Every 10 min, check directly:
  - whether the report file exists;
  - whether the task status is terminal (completed, finished, succeeded, failed, or cancelled).
- **Slow rounds.** If a round runs past 15 min, send the user one progress line.
- **A late reviewer.** While one reviewer is late, you may triage the other's report. Don't move the late reviewer's worktree until its report is in.

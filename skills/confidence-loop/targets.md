# Target kinds

What changes per kind. Read only your kind's section.

## PR or branch

- **Base check.** Run `gh pr view <n> --json baseRefName,headRefOid,mergeable,mergeStateStatus`.
  - If the base is another open PR's branch, you are in a stack (see below).
  - If the PR conflicts or is behind its base:
    - rebase if push is allowed, otherwise ask once;
    - confirm with `git diff <base head>...<new head>` that the rebase kept the base's commits.
- **Reviewer copies.** One detached worktree per reviewer at the head: `<loop dir>/wt-<reviewer>`.
- **Fix step.**
  - Commit once per round in the repo's style, then move each copy: `git -C <wt> checkout --detach <sha>`.
  - Reinstall deps if a lockfile changed.
  - A commit hook that would reformat unrelated files: format only the changed files and say so.
- **Base moved between rounds** (parent PR rewritten or merged, new commits on main):
  - rebase and re-run the checks;
  - run `git range-diff <old-base>..<old-head> <new-base>..<new-head>`;
  - record `base moved: <old>→<new>` in the delta brief.

  If only conflict-resolution lines differ, scores carry over: say so and show the range-diff. If the parent merged, retarget with `gh pr edit <n> --base <branch>` when push is allowed.
- **Non-code fixes.** The PR body, labels, and repo settings count as fixes only within what the user authorized. They aren't in the diff, so list each one in the delta brief with a verify command.
- **GitHub settings claims.** When checking one, look at both branch protection and rulesets.

## Stack (several PRs)

- **List the stack.** Every PR bottom→top, with its head SHA and base.
  - One reviewer per model reviews the whole stack.
  - It returns one `### CONFIDENCE #<n>: <0-100>` line per PR.
  - Report every PR every round, with the SHA it was last scored at.
- **CI on upper PRs.** Check whether CI runs on PRs that don't target the integration branch (`on.pull_request.branches`). If it doesn't:
  - record in the Goal that this is not a defect of the PR;
  - offer a throwaway draft PR from the stack top into the base, titled "do not merge";
  - give it any required labels, close it afterwards, and mention preview-env side effects.
- **Fix step.**
  - Commit each fix on the PR it belongs to.
  - Restack the PRs above with `git rebase --onto`, and prove they are unchanged with `git range-diff`.
  - If push is allowed, push with `--force-with-lease=<branch>:<expected sha>`.
  - Move each copy to the new top.
- **New PRs.** A PR added to the stack later gets its own scored round. No PR is skipped for looking small.

## Uncommitted work

- **Reviewer copies.** In one worktree at HEAD:
  - apply `git diff HEAD --binary`;
  - copy the untracked files from `git ls-files --others --exclude-standard`;
  - inside the copy only, run `git add -A && git commit -qm "confidence-loop snapshot rN" --no-verify`.

  That snapshot SHA is the brief's head; detach the other copies to it. Reviewers' `git checkout -- . && git clean -fd` then restores the work, not HEAD.
- **Fix step.** Leave fixes uncommitted in the user's checkout. Rebuild the snapshot in one copy (check out HEAD, clean, re-apply, commit), then detach the others to it.

## Prototype

Use the PR or uncommitted rules for the files.

- **Confidence** means it proves the stated question within the known limits it lists. It doesn't mean merge-ready.
- **Out of scope.** Production-hardening asks are OUT OF SCOPE.

## Plan, doc, or diagram

- **Pin the source.** The code the plan describes is pinned as repo + branch(es) + full SHA each, using remote branches, not the local checkout. Name which one is the source of truth.
- **Snapshots.** Make one read-only snapshot per source branch: `git worktree add --detach <loop dir>/src-<branch> <sha>`. Both reviewers share it, and there are no per-reviewer copies. Reviewers write only their report.
- **Versioning.** Every fix round saves `<name>-v<N>.<ext>`. Never overwrite or delete old versions. Add a `## Change log` line per version in the plan.
- **Fix step.**
  - Save v<N+1> and regenerate any derived files (diagram render, inventories).
  - Open the render and check it matches its source text.
  - Done when the files exist, the render matches, and the generator and spike checks pass.
- **Checks** are the generator, spike, and inventory commands behind the plan's claims.
- **Ceiling.** Tell the user at the start that docs usually top out around 90-94, and that the rest needs real work. When stopping on that, list the exact work.

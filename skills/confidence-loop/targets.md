# Target templates

Start with the defaults in [scoring.md](scoring.md). For each target replace the example checks below with observable outcomes, commands and required evidence. Apply repository rules and the user's scope. The same severity definitions apply to every kind.

## PR or branch

- Pin the repository, base, merge base and head. For GitHub use `gh pr view <n> --json baseRefName,baseRefOid,headRefOid,mergeable,mergeStateStatus` or the host equivalent. A PR based on an open PR belongs to a stack. Verify rulesets and branch protection when evaluating merge requirements.
- Require the specified behavior, relevant compatibility, protection of existing data and the project's verification steps. For UI work include representative viewports and proof of the changed interactions. With `--smoke`, compare base and head read-only on the final revision within the project's safety rules.
- For authorized fixes to committed work, follow the repository's commit style. Keep unrelated changes out. Verify the actual diff after hooks and check CI on the pushed revision. Record metadata changes separately. If the user names a fixer, verify their returned work the same way.
- When the base moves, pin both pairs of revisions. Use `git range-diff <old-base>..<old-head> <new-base>..<new-head>` and rerun affected checks. Record upstream changes separately. Resolve conflicts or retarget only within authorization. Review conflict resolutions as edits. Match any reused evidence to unchanged inputs.

## PR stack

List each PR bottom to top with its own target ID, base, head and criteria. For every PR prove it can ship with its predecessors alone. Count a defect introduced within the stack on each head where it remains. Review added PRs under an explicitly revised baseline. Preserve the original history.

Check whether CI runs on each base branch. If a required job never runs on an upper PR, mark its evidence missing. A temporary draft PR can trigger CI only with authorization. Explain preview side effects and close only the draft created for this check.

Fix the earliest affected PR within scope. Restack dependents with `git rebase --onto` when authorized. Verify each replay with `git range-diff` and recheck the base chain. For authorized rewritten pushes use `--force-with-lease=<ref>:<expected-sha>`. Record the new head and results for every layer.

## Uncommitted work

Capture HEAD, the staged and unstaged diff and intended untracked files. Exclude credentials and unrelated files. Use a disposable snapshot with a content hash or temporary commit. Confirm all reviewers see the same content. Leave user changes and the index intact. Apply approved fixes as uncommitted edits and create a new snapshot for review.

## Prototype

Use the corresponding code or document workflow. Pin the question, representative input, observable success condition and limits. Require a repeatable demonstration. Record production hardening separately unless part of the goal.

## Plan, document or diagram

Pin the source of truth, including repository revisions, inputs and generated artifacts. Give reviewers read-only snapshots. Require traceable claims, complete dependencies, consistent scope and executable next steps for plans. For diagrams require correct relationships and agreement between source and render. A reversed dependency that makes the plan impossible is major. An optional phrasing change is advisory.

Save each version and the source diff locally. Regenerate derived files, inspect visual output and repeat the agreed source comparisons, inventories or feasibility checks. Report exactly what the artifact establishes.

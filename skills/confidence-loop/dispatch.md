# Dispatch independent reviewers

## Choose before freezing

Default to Fable (`claude-fable-5-2`, high effort) and GPT/Codex (`gpt-6.2-sol`, high reasoning, fast mode). Opus means `claude-opus-5-5` at high effort. Resolve requested names and settings against the available provider catalog. Honor the user's selection. Record exact models, settings, team size, responsibilities and required subordinate reviews in the baseline.

Use new conversations each round. Pass only the filled [brief](brief.md), assigned resources and report destination. Give each reviewer the full target list. For a designated lead, require evidence of each assigned subreview before counting the lead's review as complete. If the user changes the team, record the difference and mark subjective scores as less comparable.

## Choose the available execution route

- **T3 Code.** Follow the host's delegation rules and available model catalog. Use native agents when appropriate and a fresh `delegate_task` for cross-provider or isolated reviews. Use `role: review`, `mode: async` and `isolation: worktree` for isolated code review. Confirm the pinned source is available in the prepared checkout. Follow each result's `next` instruction. Let the host manage child checkouts and completion signals.
- **Local CLI outside T3.** Use the requested provider's installed harness with explicit model and effort in a fresh session. For code, prepare an isolated disposable copy at the pinned revision per reviewer. Use the matching locked dependencies and separate databases and ports. Give write access only where required. Capture the final message if the reviewer cannot write a report directly.
- **Boat.** When requested and available, use the Boat skill. If already in a sandbox, stay there. Reuse only the designated sandbox. Check repository access, pinned pushed revisions, toolchain, storage, lifetime and harness access first. An unpushed snapshot needs authorization to publish. Provide isolated copies inside the sandbox and inline the sanitized brief and evidence. Run services there. Confirm submission before retrying a timeout. Record the sandbox ID and follow the Boat skill for cleanup.

## Validate and resume

Match reports to the assigned round, exact revisions, criteria, models and tasks. Require an independent score per target and proof of all required assignments. Save the completed report even if a peer fails. Record a setup failure as missing evidence.

If a required reviewer cannot run, preserve completed work and mark the review incomplete. Report the exact gap. Resume only the missing assignment once available at the same revision. Avoid silent substitutions, duplicate dispatch and dropping a reviewer. A different revision needs fresh review according to the loop's verification rules.

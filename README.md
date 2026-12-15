# skills

Personal agent skills.

## Install

```sh
npx skills add cesarh1094/skills --skill boat
npx skills add cesarh1094/skills --skill confidence-loop
npx skills add cesarh1094/skills --skill slack-voice
```

Or copy `skills/<name>` into `~/.claude/skills/`.

## Skills

- `boat`: run and monitor Boat tasks, reuse sandbox for follow-ups
- `confidence-loop`: two reviewers on different models score work 0-100; triage, fix, re-run toward 100
- `slack-voice`: Slack drafts in your own voice; reads the conversation first, local SQLite cache of your messages (needs Go)

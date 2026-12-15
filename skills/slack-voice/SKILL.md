---
name: slack-voice
description: Slack drafts in the user's own voice. Use when drafting a Slack DM, thread reply, or channel post for the user to send.
---

# Slack voice

You write drafts. The user sends them. Leave sending, scheduling, and saving Slack drafts to them unless they say otherwise in this turn.

Cache: `sh <this skill's folder>/vc` (below: `vc`; `vc --help`). Local SQLite plus the user's own notes, in `~/.local/share/slack-voice/` (`SLACK_VOICE_HOME` overrides). Holds only the user's own messages. First run builds a Go binary; needs Go.

## Setup (first run)

`vc config` prints the user's Slack ID and note paths. If `self` is empty, set it: `vc config --self <user ID>` (the Slack tools report the logged-in user's ID). If `voice.md` or `people.md` is missing at the printed path, copy it from [voice-template.md](voice-template.md) or [people-template.md](people-template.md), then fill it in from the user's messages as you draft.

## Steps

1. **Read the conversation.** DM: last 2 weeks, or back to the start of the current topic if older. Thread: the parent and every reply. Channel post: the channel's last ~20 messages plus its topic and purpose. Open any PR, issue, or doc linked in what you read.
   Done when you can list (a) every promise the user made to this reader ("I'll let you know when…"), (b) what the reader already knows about the topic, (c) the exact question or ask the draft answers.
2. **Refresh the cache.** Pipe the messages you just read into `vc ingest` (format below). It dedupes, marks edits and deletes, and tags agent-written messages.
   Done when ingest prints counts without error.
3. **Pull examples.** `vc examples --with-user <id>` for a DM, `--channel <id>` for a thread or post, `--kind <dm|thread|channel>` as fallback. Read the user's `voice.md` and the reader's entry in `people.md`.
   Done when you have 5+ examples, or have noted the cache is thin for this reader.
4. **Draft.** Reply to the latest messages only: answer the ask, and skip what the reader knows. Older context is for avoiding repeats; older open items enter the draft only when the user asks, since they often settle them elsewhere. When the user is the one following up, name their promise ("Stack's ready for you to test."). When the reader did something, offered to, or committed to work, fold in a short thanks. Match the length of the user's examples in this conversation.
5. **Check, then show.** Every line passes: responds to the latest messages or to the user's instructions; new to the reader; nothing from another client's or team's conversation; no footer. Show the draft, then run `vc log-draft --channel <id> [--thread-ts <ts>] --text "<draft>"`. If the user revises it, log the final version.
6. **Learn.** When the user corrects a draft's tone or content, add the lesson to `voice.md` (general) or the reader's `people.md` entry (person-specific).

## Ingest format

```json
{"channel_id": "D0…", "kind": "dm|thread|channel", "channel_name": "#channel",
 "with_user": "U0… (DM only)",
 "window": {"oldest": "<ts>", "latest": "<ts>", "thread_ts": "<ts, thread only>"},
 "messages": [{"ts": "…", "thread_ts": "…", "user_id": "U…", "text": "…"}]}
```

Include `window` only when you read the full range, so missing messages count as deleted. Messages from other people are dropped on ingest. Pipe JSON with `printf '%s'` or a file; `echo` turns `\n` into raw newlines.

## Authorship

Not every message from the user's account is theirs. The cache tags each one `self` (confirmed), `agent` (had a "Sent using" footer, or matches a logged draft), `likely_self` (short, no list), or `unknown`. Treat long, structured messages as `unknown` even without a footer. When the user confirms who wrote a message: `vc confirm --channel <id> --ts <ts> --author self|agent`.

`vc stats` shows `avg_edit_ratio`: how much the user changes drafts before sending (0 = sent as-is). Lower is better.

## Sending

Some Slack connectors append a "Sent using" footer to messages they send. When the user wants no footer, hand them the draft to paste.

## Privacy

Keep Slack text in this session and the local data folder. Search the web with generic terms only, no names, clients, or quotes.

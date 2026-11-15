---
disable-model-invocation: true
name: to-skill
description: "Distill an intention or this session's proven method into a durable skill in ~/.claude/skills/ or a slash command in ~/.claude/commands/."
---

Turn an intention into a durable skill, or into a slash command when one file is enough.

## 1. Intent

Index the session: the user's point beneath the phrasing, and the proven method if one emerged (encode how we actually did it, not the first attempt). `$ARGUMENTS` steers what to extract; the session supplies substance. Fill: "When this skill fires, the session ___." Can't fill it crisply → ask ONE question.

## 2. Routing gate

Command instead if: single-file intention, user-typed trigger, no supporting resources. Skill if ANY of: companion files (references/, scripts/, templates/), should fire automatically on matching tasks, or an engine multiple commands share. Verdict "command" → skip step 3; draft one file in directive voice, no session-specific nouns unless they are the point, `$ARGUMENTS` wired in with what empty means; step 5 writes `~/.claude/commands/<kebab-name>.md`. Borderline → make it a question in step 3.

## 3. Q&A (AskUserQuestion, batched — escalate to /qna for big scope)

Settle at minimum:

- **Auto-invocable or manual-only?** Decides the frontmatter (step 4).
- **Structure:** one lean SKILL.md, or SKILL.md + references/ loaded per-phase (SKILL.md orchestrates, references carry the bulk, one level deep)? Scripts for the deterministic parts?
- **Location:** flat `~/.claude/skills/<name>/` only — a nested dir never registers, and no command stub is ever placed in front of a skill (manual-only is the frontmatter flag, not a stub).
- **Name:** kebab, collision-checked against existing skills AND commands.

## 4. Draft under doctrine

Apply the Doctrine and the frontmatter rule from `~/.claude/skills/distill/SKILL.md` (`## Doctrine`) — the single home for both; never restate them here. Skill-specific additions: no model pinning.

Then run the reviewer loop from `~/.claude/skills/distill/SKILL.md` (`## Flow` step 2) on the draft — converge, keep the metrics for delivery. No user round-trips inside the loop.

## 5. Confirm, scaffold, deliver

Show the full SKILL.md + directory tree (each planned reference/script with a one-line purpose) + token count. AskUserQuestion: **Approve** / **Tweak** / **another /qna round**. Never scaffold unconfirmed. On approve: create `~/.claude/skills/<name>/` (+ references, scripts), or the one command file. Deliver the file tree, invocation(s), one concrete moment a session would reach for it, and that a fresh session registers it.

# Claudik (public)

My Claude Code home — the shareable half of it.

This repository is a **generated, sanitized mirror** of a private `~/.claude`.
A manifest in the private repo decides what ships; a deny scan over the rendered
tree fails the sync if anything private survives (client names, internal hosts,
personal contact details, absolute home paths, credential-shaped values).
Nothing here is hand-edited — edits happen in the private original.

## What's inside

| Path | What it is |
|---|---|
| `CLAUDE.md` | The always-loaded global context: working style, output conventions, hard safety rules |
| `skills/` | The skills that work outside my machine, such as web motion (`transitions-dev`) |
| `commands/` | Slash commands, mostly thin entry points into the skills |
| `agents/` | Subagent definitions |
| `docs/` | A tutorial for starting a React project |
| `rules/` | `paths:`-scoped rules that load only when matching files are touched |
| `hooks/claudik-mirror-src/` | Go source of the tool that renders this mirror |

## What's deliberately missing

Personal and team memory, session transcripts, anything naming a client or an
internal host, and the skills that only work against private infrastructure
(servers, self-hosted Sentry/Plane, private CLIs). Some documents therefore
reference a skill or doc that isn't here — that's the scrub, not a bug.

## Using it

Clone into `~/.claude` (or copy the parts you want). `settings.json` shows how the
guard and lint hooks (`claude-guards`, `memorylint`) are wired; their sources are not
part of this mirror.

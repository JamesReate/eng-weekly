# Inputs

One folder per ISO week (e.g. `2026-W28/`). Contents:

| File | How it gets here |
|---|---|
| `auto/prs-*.json`, `auto/issues-*.json`, `auto/argocd-apps.json`, `auto/trello.json`, `auto/mobile-releases.json` | `scripts/collect.sh <week>` |
| `week-config.yaml` | You edit it (copy `template/week-config.yaml`, or last week's) — or give the facts in chat and Claude fills it |
| `meeting-notes-*.md` (or `.txt`) | Paste your daily/standup meeting summaries, any filenames |
| `slack-issues.md` | Paste relevant Slack threads/issues, rough format fine |

Then ask Claude Code: **"Generate the weekly report for 2026-W28"** — it follows
`../REPORT-STANDARD.md` and writes `../reports/2026-W28.html`.

This folder is gitignored (except this README): meeting notes and issue threads
are sensitive company detail.

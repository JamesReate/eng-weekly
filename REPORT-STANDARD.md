# Report Standard — Engineering Weekly

This is the contract for generating `reports/<week>.html`. The visual reference is
`template/sample-report.html` — a generated report must match its structure and styling.
Audience: CEO / exec. Page 1 must stand alone; a reader who never scrolls past the first
screen gets the complete picture.

## Voice

- Business language on page 1. Say "payroll data migration", not "api.migration gRPC projections".
- Every theme line answers: what moved this week, and what does that mean for the goal.
- Honest status. "At risk" is information, not failure. Never bury a slipped date.
- No filler. If a section has nothing, one line: "None this week."

## Page 1 — sections in order

1. **Header** — "{Company} · Engineering Weekly" (company from `settings.yaml`), week
   range (e.g. "Jul 6 – Jul 12, 2026", week id), prepared-by, overall status pill
   (On track / Mixed / At risk).
2. **Executive summary** — max 3 bullets, one line each. The week in plain language:
   biggest thing shipped, biggest thing in motion, biggest concern (if any).
3. **KPI strip** — 4–5 stat tiles: PRs merged · PRs open · Production releases ·
   Mobile build (version, store status) · optionally Incidents. Delta vs last week
   where meaningful. Label sentence-case, value semibold, no trailing colons.
4. **Themes** — 3–5 curated workstreams. Each row: theme name · status pill
   (On track / At risk / Blocked / Done) · one-line progress this week · owner(s) by
   first name. Themes persist week to week from `week-config.yaml`.
5. **Team focus** — one row per team member (roster in `settings.yaml` `team:`): name ·
   what they're on this week (theme-linked, plain language). Derive from the sources each
   person actually shows up in — PRs for engineers, but Trello/meetings/Slack for
   coordination roles (a project coordinator who leads, unblocks, and runs testing
   rarely makes PRs). Leadership and unblocking work is reportable work.
6. **Releases & environments** — compact: Production (what went out, when),
   Dev/staging (notable), Mobile (build, rollout state).
7. **Risks & issues** — from Slack issues, GitHub issues (open bugs), and meeting notes.
   Each: one line + status (New / Monitoring / Resolved). Icon + label, never color alone.
8. **Next week** — 2–3 bullets of intent.
9. **Footer** — generation date, sources included (e.g. "GitHub · ArgoCD · daily notes"),
   "Detail in addendum".

## Addendum pages (optional, after a page break)

- **A. Delivery detail** — merged/open PRs grouped by repo, one line each (title, author, date);
  then open/closed issues grouped by repo, one line each (title, assignee, label).
- **B. Deploy detail** — ArgoCD apps: env, image/revision, sync/health, last deploy time.
- **C. Notes digest** — condensed daily-meeting decisions and Slack issues with context.

Skip any addendum section whose data source isn't configured.

## Layout & style rules

- Single self-contained HTML file. No external requests (fonts, CDNs, images) — inline
  everything. System sans: `system-ui, -apple-system, "Segoe UI", sans-serif`.
- Fits one screen at 1280×800 without scrolling for sections 1–8; A4 portrait when printed
  (`@page { size: A4; margin: 12mm }`), addendum pages behind `page-break-before`.
- Keep the `<!-- ==================== ADDENDUM ==================== -->` comment marker
  before the addendum — `scripts/render-pdf.sh` splits on it for the page-1-only PDF.
- After writing the HTML, run `scripts/render-pdf.sh <week>` and verify the page-1 PDF
  is exactly 1 page.
- Two-column grid for the middle sections (Themes+Team left/wide, Releases+Risks right),
  KPI strip full-width. Compact: 12–13px body, generous only in the summary.
- Light theme is the print/send target. Keep ink dark on white; hairline borders
  `rgba(11,11,11,0.10)`; secondary ink `#52514e`; muted `#898781`.
- **Status colors (fixed, never decorative):** good `#0ca30c` · warning `#fab219` ·
  serious `#ec835a` · critical `#d03b3b`. Always paired with a text label (pill),
  never color alone. Warning/serious pills get a tinted background with dark text
  (they're sub-3:1 as pure ink on white).
- Stat-tile values use proportional figures (no `tabular-nums` at display size).
  Deltas signed, colored by direction-×-goodness (up-good green `#006300`), with ▲/▼ glyph.
- No charts on page 1 unless a number genuinely needs a trend; if added, follow the
  dataviz method (thin marks, one axis, validated palette).

## Generation checklist

1. Read `settings.yaml` (company, roster) and `inputs/<week>/week-config.yaml`
   (themes, mobile build, manual notes).
2. Read `inputs/<week>/auto/*.json` (PRs, issues, ArgoCD, Trello) — compute KPIs,
   per-person work, releases.
3. Read meeting notes + Slack pastes — extract decisions, risks, issue statuses.
4. Cross-check: every theme has a status and a this-week line; every team member appears
   exactly once in Team focus; every risk has a status.
5. Write `reports/<week>.html` per this standard; verify it renders and prints to one
   page (+ addendum); flag anything you inferred with low confidence for human review.

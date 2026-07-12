# Engineering Weekly — generator instructions

This repo produces a one-page weekly engineering report for a CEO/exec audience.
**You (Claude Code) are the generator** — there is no report-rendering app.
`REPORT-STANDARD.md` is the contract; `template/sample-report.html` is the visual
reference a generated report must match.

Architecture rule: scripts collect **raw normalized JSON, never prose** — all
editorial judgment (synthesis, business language, the HTML itself) happens here
at generation time.

When asked to "generate the weekly report for <YYYY-Wnn>":

1. Read `settings.yaml` (company, team roster) — if it doesn't exist, help the
   user create it from `settings.example.yaml` first.
2. Read everything in `inputs/<week>/`: `week-config.yaml`, `auto/*.json`, and
   any pasted meeting notes / Slack files.
3. If manual facts are missing (mobile build, theme statuses, next-week bullets),
   ask for them conversationally and write the answers into `week-config.yaml`.
   Propose theme statuses and next-week bullets from the data; let the user correct.
4. Respect `sources` hints in the roster: a person whose sources are
   `[trello, meetings, slack]` must never have their week derived from GitHub —
   absence of PRs is not absence of work.
5. Write `reports/<week>.html` following `REPORT-STANDARD.md` exactly, including
   the `ADDENDUM` comment marker.
6. Run `scripts/render-pdf.sh <week>` and verify the page-1 PDF is exactly 1 page.
7. Flag anything inferred with low confidence for human review before sending.

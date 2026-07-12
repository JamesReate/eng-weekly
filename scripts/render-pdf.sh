#!/usr/bin/env bash
# Render a weekly report to PDF via headless Chrome/Chromium.
# Usage: scripts/render-pdf.sh 2026-W28
# Writes reports/<week>.pdf (full) and reports/<week>-page1.pdf (one-pager only).
# Set CHROME=/path/to/chrome to override browser detection.
set -euo pipefail

WEEK="${1:?usage: render-pdf.sh <YYYY-Wnn>}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
HTML="$ROOT/reports/$WEEK.html"
[ -f "$HTML" ] || { echo "ERROR: $HTML not found — generate the report first." >&2; exit 1; }

find_chrome() {
  [ -n "${CHROME:-}" ] && { echo "$CHROME"; return; }
  local c
  for c in \
    "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" \
    "/Applications/Chromium.app/Contents/MacOS/Chromium" \
    google-chrome google-chrome-stable chromium chromium-browser; do
    if [ -x "$c" ] || command -v "$c" >/dev/null 2>&1; then echo "$c"; return; fi
  done
  return 1
}
CHROME_BIN="$(find_chrome)" || {
  echo "ERROR: Chrome/Chromium not found — install it or set CHROME=/path/to/chrome." >&2
  exit 1
}

"$CHROME_BIN" --headless --disable-gpu --no-pdf-header-footer \
  --print-to-pdf="$ROOT/reports/$WEEK.pdf" "file://$HTML" >/dev/null 2>&1

# Page-1-only: strip everything from the addendum marker onward.
TMP="$(mktemp -d)/page1.html"
sed '/==================== ADDENDUM ====================/,$d' "$HTML" > "$TMP"
printf '</body></html>\n' >> "$TMP"
"$CHROME_BIN" --headless --disable-gpu --no-pdf-header-footer \
  --print-to-pdf="$ROOT/reports/$WEEK-page1.pdf" "file://$TMP" >/dev/null 2>&1
rm -f "$TMP"

echo "Wrote reports/$WEEK.pdf and reports/$WEEK-page1.pdf"

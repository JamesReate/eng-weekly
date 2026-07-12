#!/usr/bin/env bash
# Collect automatic inputs for the weekly report into inputs/<week>/auto/.
# Usage: scripts/collect.sh 2026-W28 [start-date end-date]
# Dates default to the Monday of the current week → today if omitted (YYYY-MM-DD).
#
# Config: settings.yaml (copy settings.example.yaml). Secrets: .env (.env.example).
# Everything except GitHub is optional — sections absent from settings.yaml are
# skipped with a note, never an error.
set -euo pipefail

WEEK="${1:?usage: collect.sh <YYYY-Wnn> [start end]}"
START="${2:-$(date -v-mon +%Y-%m-%d 2>/dev/null || date -d 'last monday' +%Y-%m-%d)}"
END="${3:-$(date +%Y-%m-%d)}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DIR="$ROOT/inputs/$WEEK/auto"

[ -f "$ROOT/settings.yaml" ] || {
  echo "ERROR: settings.yaml not found — copy settings.example.yaml to settings.yaml and edit it." >&2
  exit 1
}
mkdir -p "$DIR"

# Read a simple "key: value" scalar under a top-level section of settings.yaml.
# Only for flat scalars (double-quoted or bare); lists and maps are parsed by
# the Go collector, not here.
yget() {
  awk -v sec="$1" -v key="$2" '
    /^[^[:space:] #]/ { insec = ($0 ~ "^" sec ":") }
    insec && $0 ~ "^[[:space:]]+" key ":" {
      sub("^[[:space:]]+" key ":[[:space:]]*", "")
      sub(/[[:space:]]*#.*$/, "")
      gsub(/^"|"$/, "")
      print; exit
    }' "$ROOT/settings.yaml"
}

GH_ORG="$(yget github org)"
[ -n "$GH_ORG" ] || { echo "ERROR: github.org missing from settings.yaml" >&2; exit 1; }

ARGO_CONTEXT="${ARGO_CONTEXT:-$(yget argocd kube_context)}"
ARGO_NS="$(yget argocd namespace)"; ARGO_NS="${ARGO_NS:-argocd}"
VPN_CHECK="$(yget argocd vpn_check)"

# Fail fast: if a vpn_check command is configured, it must succeed before we
# spend time collecting (typical use: the cluster is only reachable over VPN).
# SKIP_ARGO=1 deliberately collects without ArgoCD data.
if [ -n "$ARGO_CONTEXT" ] && [ "${SKIP_ARGO:-}" != "1" ] && [ -n "$VPN_CHECK" ] \
   && ! bash -c "$VPN_CHECK" >/dev/null 2>&1; then
  echo "ERROR: argocd.vpn_check failed ($VPN_CHECK) — bring the VPN up and re-run." >&2
  echo "       Or re-run with SKIP_ARGO=1 to collect without ArgoCD data." >&2
  exit 1
fi

echo "Collecting $WEEK ($START → $END) into $DIR"

# --- GitHub PRs across the org (merged + open + created this week) ---
gh search prs --owner "$GH_ORG" --merged-at "$START..$END" \
  --json repository,title,author,closedAt,url --limit 200 > "$DIR/prs-merged.json"
gh search prs --owner "$GH_ORG" --state open \
  --json repository,title,author,createdAt,updatedAt,url,isDraft --limit 200 > "$DIR/prs-open.json"
gh search prs --owner "$GH_ORG" --created "$START..$END" \
  --json repository,title,author,state,url --limit 200 > "$DIR/prs-created.json"
echo "  PRs: $(jq length "$DIR/prs-merged.json") merged, $(jq length "$DIR/prs-open.json") open"

# --- GitHub issues across the org (closed + open + created this week) ---
gh search issues --owner "$GH_ORG" --closed "$START..$END" \
  --json repository,title,author,assignees,labels,closedAt,url --limit 200 > "$DIR/issues-closed.json"
gh search issues --owner "$GH_ORG" --state open \
  --json repository,title,author,assignees,labels,createdAt,updatedAt,url --limit 200 > "$DIR/issues-open.json"
gh search issues --owner "$GH_ORG" --created "$START..$END" \
  --json repository,title,author,assignees,labels,state,url --limit 200 > "$DIR/issues-created.json"
echo "  Issues: $(jq length "$DIR/issues-closed.json") closed, $(jq length "$DIR/issues-open.json") open"

# --- ArgoCD application state via kubectl (optional) ---
# --context is passed explicitly so your active kubectl context is untouched.
if [ -z "$ARGO_CONTEXT" ]; then
  echo "  ArgoCD: skipped (no argocd.kube_context in settings.yaml)"
elif [ "${SKIP_ARGO:-}" = "1" ]; then
  echo "  ArgoCD: skipped (SKIP_ARGO=1)"
else
  if ! kubectl --context "$ARGO_CONTEXT" get ns "$ARGO_NS" >/dev/null 2>&1; then
    echo "" >&2
    echo "ERROR: cluster '$ARGO_CONTEXT' is unreachable (VPN still connecting?)." >&2
    echo "       ARGO_CONTEXT overrides the context; SKIP_ARGO=1 skips ArgoCD." >&2
    exit 1
  fi
  kubectl --context "$ARGO_CONTEXT" get applications -n "$ARGO_NS" -o json \
    | jq '[.items[] | {name: .metadata.name,
                       project: .spec.project,
                       revision: .status.sync.revision,
                       images: (.status.summary.images // []),
                       sync: .status.sync.status,
                       health: .status.health.status,
                       lastDeploy: (.status.operationState.finishedAt // null)}]' \
    > "$DIR/argocd-apps.json"
  echo "  ArgoCD: $(jq length "$DIR/argocd-apps.json") applications"
fi

# --- Trello boards (Go collector; boards + list mapping in settings.yaml) ---
if [ -f "$ROOT/.env" ] && grep -q '^TRELLO_API_KEY=.' "$ROOT/.env"; then
  if command -v go >/dev/null 2>&1; then
    (cd "$ROOT/collector" && go run . trello -root "$ROOT" -week "$WEEK" -start "$START" -end "$END")
  else
    echo "  Trello: skipped (Go not installed — https://go.dev/dl/)"
  fi
else
  echo "  Trello: skipped (no TRELLO_API_KEY in .env — see .env.example)"
fi

# --- Latest mobile app tags/releases (optional) ---
MOBILE_REPO="$(yget mobile repo)"
if [ -n "$MOBILE_REPO" ]; then
  gh api "repos/$MOBILE_REPO/releases" \
    --jq '[.[:5][] | {tag: .tag_name, name: .name, published: .published_at}]' \
    > "$DIR/mobile-releases.json" 2>/dev/null || echo "[]" > "$DIR/mobile-releases.json"
else
  echo "  Mobile: skipped (no mobile.repo in settings.yaml)"
fi

echo "Done. Now add meeting notes / slack issues / week-config.yaml to inputs/$WEEK/"

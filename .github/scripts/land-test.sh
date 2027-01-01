#!/usr/bin/env bash
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

cat >"$tmp/gh" <<'FAKE'
#!/usr/bin/env bash
case "$*" in
  "repo view"*) echo o/r ;;
  "pr view"*)
    labeled=false
    if [[ -e $FAKE/labeled && -z ${UNLABELED:-} ]]; then labeled=true; fi
    printf '%s\t%s\t%s\t%s\tmain\t%s\t%s\n' OPEN "${DRAFT:-false}" "${FORK:-false}" "${HEAD_SHA:-abc}" "${MERGEABLE:-MERGEABLE}" "$labeled" ;;
  "pr comment"*) ;;
  *"/labels"*) touch "$FAKE/labeled" ;;
  *actions/runs*) jq -rn "{workflow_runs: [${RUNS%,}]} | ${!#}" ;;
  *"/status "*) printf '%b' "${STATUSES:-}" ;;
  "pr merge"*) echo "$*" >"$FAKE/merged" ;;
  *) echo "unexpected: $*" >&2; exit 1 ;;
esac
FAKE
chmod +x "$tmp/gh"

run() { printf '{id:%s,workflow_id:"%s",name:"%s",event:"%s",status:"%s",conclusion:"%s"},' "$1" "$2" "$2" "$3" "${4:-completed}" "${5:-success}"; }
ci=$(run 10 CI push)
checks=$(run 20 pr-check pull_request)
green=$ci$checks

failed=0
try() {
  local want=$1 title=$2
  shift 2
  rm -f "$tmp/labeled" "$tmp/merged"
  env PATH="$tmp:$PATH" FAKE="$tmp" RUNS="$green" LAND_INTERVAL=0 LAND_TRIES=2 "$@" \
    "$here/land.sh" 7 abc >"$tmp/out" 2>&1 || true
  local got=kept
  if [[ -e $tmp/merged ]]; then got=merged; fi
  if [[ $got == "$want" ]]; then
    echo "ok   $title"
  else
    echo "FAIL $title: $got"
    cat "$tmp/out"
    failed=1
  fi
}

try merged "check xanh"
grep -q -- '--squash --match-head-commit abc' "$tmp/merged" || { echo "FAIL thiếu --match-head-commit"; failed=1; }
try merged "workflow bỏ qua không chặn" RUNS="$green$(run 30 land-reset pull_request completed skipped)"
try merged "lần đỏ cũ đã có lần mới xanh" RUNS="$green$(run 19 pr-check pull_request completed failure)"
try kept "lần mới nhất đỏ" RUNS="$green$(run 21 pr-check pull_request completed failure)"
try kept "cùng workflow, event khác đỏ" RUNS="$green$(run 9 CI pull_request completed failure)"
try kept "head khác SHA đã review" HEAD_SHA=def
try kept "workflow đang chạy" RUNS="$green$(run 30 extra push in_progress null)"
try kept "thiếu workflow bắt buộc" RUNS="$checks"
try kept "không có workflow nào" RUNS=""
try kept "workflow bắt buộc bị skip" RUNS="$checks$(run 10 CI push completed skipped)"
try kept "commit status đỏ" STATUSES='bot\tcompleted\tfailure\n'
try kept "commit status đang chờ" STATUSES='bot\tpending\tpending\n'
try kept "draft" DRAFT=true
try kept "PR từ fork" FORK=true
try kept "conflict" MERGEABLE=CONFLICTING
try kept "chưa rõ conflict" MERGEABLE=UNKNOWN
try kept "label đã bị gỡ" UNLABELED=1

exit "$failed"

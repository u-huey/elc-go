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
  *check-runs*) printf '%b' "$RUNS" ;;
  "pr merge"*) echo "$*" >"$FAKE/merged" ;;
  *) echo "unexpected: $*" >&2; exit 1 ;;
esac
FAKE
chmod +x "$tmp/gh"

ok='completed\tsuccess'
names=$(sed -n 's/^required=(\(.*\))$/\1/p' "$here/land.sh")
green=""
for name in $names; do green+="$name\t$ok\n"; done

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
try merged "check bỏ qua thêm không chặn" RUNS="${green}unlabel\tcompleted\tskipped\n"
try kept "head khác SHA đã review" HEAD_SHA=def
try kept "check đỏ" RUNS="${green}extra\tcompleted\tfailure\n"
try kept "check đang chạy" RUNS="${green}extra\tin_progress\t-\n"
try kept "thiếu check bắt buộc" RUNS="pr-check\t$ok\n"
try kept "không có check nào" RUNS=""
try kept "check bắt buộc bị skip" RUNS="${green//success/skipped}"
try kept "draft" DRAFT=true
try kept "PR từ fork" FORK=true
try kept "conflict" MERGEABLE=CONFLICTING
try kept "chưa rõ conflict" MERGEABLE=UNKNOWN
try kept "label đã bị gỡ" UNLABELED=1

exit "$failed"

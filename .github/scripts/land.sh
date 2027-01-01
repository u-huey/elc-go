#!/usr/bin/env bash
set -euo pipefail

pr=${1:?dùng: land.sh <PR> <SHA đã review>}
sha=${2:?dùng: land.sh <PR> <SHA đã review>}
base=${LAND_BASE:-main}
required=(CI pr-check)

die() {
  echo "land: $*" >&2
  exit 1
}

check_pr() {
  IFS=$'\t' read -r state draft fork head target mergeable labeled < <(
    gh pr view "$pr" --json state,isDraft,isCrossRepository,headRefOid,baseRefName,mergeable,labels \
      --jq '[.state,.isDraft,.isCrossRepository,.headRefOid,.baseRefName,.mergeable,any(.labels[]; .name=="land")]|@tsv'
  )
  [[ $state == OPEN ]] || die "PR #$pr không mở ($state)"
  [[ $draft == false ]] || die "PR đang draft"
  [[ $fork == false ]] || die "PR từ fork"
  [[ $target == "$base" ]] || die "base là $target, không phải $base"
  [[ $head == "$sha" ]] || die "head là $head, khác SHA đã review $sha: review lại"
  [[ $mergeable != CONFLICTING ]] || die "PR bị conflict"
}

repo=$(gh repo view --json nameWithOwner --jq .nameWithOwner)
check_pr
gh pr comment "$pr" --body "Review sạch (claude-agent/sonnet) tại $sha."
gh api "repos/$repo/issues/$pr/labels" -f 'labels[]=land' >/dev/null

for ((i = 0; i < ${LAND_TRIES:-90}; i++)); do
  check_pr
  [[ $labeled == true ]] || die "label land đã bị gỡ"
  runs=$(gh api "repos/$repo/actions/runs?head_sha=$sha&per_page=100" \
    --jq '.workflow_runs | group_by([.workflow_id, .event]) | map(max_by(.id))[] | [.name, .status, .conclusion // "-"] | @tsv')
  statuses=$(gh api "repos/$repo/commits/$sha/status" \
    --jq '.statuses[] | [.context, (if .state == "pending" then "pending" else "completed" end), .state] | @tsv')
  runs+=$'\n'$statuses
  bad=$(awk -F'\t' '$2 == "completed" && $3 !~ /^(success|skipped|neutral)$/ {print $1}' <<<"$runs")
  [[ -z $bad ]] || die "check đỏ: $bad"
  waiting=$(awk -F'\t' 'NF && $2 != "completed" {print $1}' <<<"$runs")
  for name in "${required[@]}"; do
    grep -qxF "$name"$'\tcompleted\tsuccess' <<<"$runs" || waiting+=" $name"
  done
  if [[ -z $waiting && $mergeable == MERGEABLE ]]; then
    gh pr merge "$pr" --squash --match-head-commit "$sha"
    echo "land: đã gộp PR #$pr tại $sha"
    exit 0
  fi
  sleep "${LAND_INTERVAL:-20}"
done
die "hết giờ chờ check, chạy lại lệnh này"

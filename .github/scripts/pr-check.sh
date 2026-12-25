#!/usr/bin/env bash
set -euo pipefail

body=$(printf '%s' "${PR_BODY:-}" | tr -d '\r' | perl -0pe 's/<!--.*?-->//gs')
failed=0

if ! grep -qiE '(^|[^[:alnum:]_])closes #[0-9]+' <<<"$body"; then
  echo "Thiếu 'Closes #N'."
  failed=1
fi

verification=$(awk '/^[[:space:]]*```/{code = !code} !code && /^## /{inside = /^## Verification/} inside' <<<"$body")

count() { { grep -oE "$1" <<<"$verification" || true; } | wc -l | tr -d ' '; }
images=$(count '!\[[^]]*\]\([^)]+\)|<img ')
videos=$(count '<video |^https://github\.com/user-attachments/assets/[[:alnum:]-]+ *$')
output_lines=$(awk '/^[[:space:]]*```/{code = !code; next} code && NF' <<<"$verification" | wc -l | tr -d ' ')

if ((videos == 0 && images == 0 && output_lines == 0)); then
  echo "Mục Verification cần kết quả lệnh trong khối code, hoặc ảnh, video."
  failed=1
fi

exit "$failed"

#!/bin/sh
# Ringkasan cakupan per paket (berbobot jumlah statement) dari cover.out, dalam format Markdown.
# Pakai: cd backend && go test -p 1 -coverpkg=./internal/concepts/...,./internal/syncs/...,./internal/api/... -coverprofile=cover.out ./internal/... && sh scripts/coverage-summary.sh
set -eu
f="${1:-cover.out}"
[ -f "$f" ] || { echo "berkas $f tidak ada; jalankan go test dengan -coverprofile dulu" >&2; exit 1; }
echo "| Paket | Statement | Tercakup | Cakupan |"
echo "|---|---:|---:|---:|"
awk 'NR>1 {
  split($1, a, ":"); n = split(a[1], p, "/"); dir = p[1]; for (i = 2; i < n; i++) dir = dir "/" p[i]
  stm[dir] += $2; if ($3 > 0) cov[dir] += $2; ts += $2; if ($3 > 0) tc += $2
}
END {
  for (d in stm) printf "| `%s` | %d | %d | %.1f%% |\n", d, stm[d], cov[d], 100 * cov[d] / stm[d]
  printf "| **Total** | %d | %d | **%.1f%%** |\n", ts, tc, 100 * tc / ts
}' "$f" | sort

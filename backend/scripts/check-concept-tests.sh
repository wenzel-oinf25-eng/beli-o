#!/bin/sh
# C8: tiap concept minimal 5 fungsi tes, dan subtes bernama mengikuti klausa requires/effects
# (requires_..., effects_...). Dijalankan dari backend/: sh scripts/check-concept-tests.sh
set -eu
fail=0
for dir in internal/concepts/*/; do
  c=$(basename "$dir")
  funcs=$(cat "$dir"*_test.go | grep -c '^func Test' || true)
  subs=$(cat "$dir"*_test.go | grep -c 't\.Run("' || true)
  req=$(cat "$dir"*_test.go | grep -c 't\.Run("requires' || true)
  eff=$(cat "$dir"*_test.go | grep -c 't\.Run("effects' || true)
  printf '%-22s fungsi=%-3s subtes=%-3s requires=%-3s effects=%s\n' "$c" "$funcs" "$subs" "$req" "$eff"
  [ "$funcs" -ge 5 ] || { echo "  GAGAL: $c punya $funcs fungsi tes (minimal 5)"; fail=1; }
  [ "$req" -ge 1 ] || { echo "  GAGAL: $c tidak punya subtes requires_..."; fail=1; }
  [ "$eff" -ge 1 ] || { echo "  GAGAL: $c tidak punya subtes effects_..."; fail=1; }
done
exit $fail

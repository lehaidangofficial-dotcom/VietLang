#!/bin/sh
# Chạy toàn bộ kiểm tra: ví dụ cũ (so với bản gốc) + các file tests/t*.viet (so với .expected)
cd "$(dirname "$0")/.."
EXE=${1:-./vietlang_test.exe}
fail=0
for f in vi_du/*.viet; do b=$(basename "$f" .viet)
  [ -f tests/baseline/$b.out ] || continue  # ví dụ mới (vd: giao diện) không so sánh
  "$EXE" "$f" </dev/null > tests/_out.txt 2>&1
  if cmp -s tests/baseline/$b.out tests/_out.txt; then echo "OK   $f"; else echo "LỖI $f"; fail=1; fi
done
for f in tests/t*.viet; do e="${f%.viet}.expected"
  "$EXE" "$f" </dev/null > tests/_out.txt 2>&1
  if cmp -s "$e" tests/_out.txt; then echo "OK   $f"; else echo "LỖI $f"; diff "$e" tests/_out.txt | head -5; fail=1; fi
done
rm -f tests/_out.txt tests/*.new
exit $fail

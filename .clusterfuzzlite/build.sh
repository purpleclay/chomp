#!/bin/bash -eu
# Builds every target in fuzz/fuzz_test.go and writes it to $OUT. Seeds passed to
# f.Add aren't included, as they are only read by `go test`

cd "$SRC/chomp"

for target in $(grep -oP '^func \KFuzz\w+' fuzz/fuzz_test.go); do
  compile_native_go_fuzzer_v2 github.com/purpleclay/chomp/fuzz "$target" "$target"
done

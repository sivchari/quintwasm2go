#!/bin/sh
set -eu
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
dist=${DIST:-$stage}
if test -z "${DIST:-}"; then
  case "$1" in
    v*) gh release download "$1" --repo sivchari/quint-wasm --dir "$stage" \
          --pattern quint.wasm --pattern evaluator.wasm --pattern SHA256SUMS ;;
    *) gh run download "$1" --repo sivchari/quint-wasm -n quint-wasm -D "$stage" ;;
  esac
fi
(cd "$dist" && shasum -a 256 -c SHA256SUMS)
for module in quint evaluator; do
  shasum -a 256 "$dist/$module.wasm" | awk '{print $1}' | cmp - "$module.wasm.sha256"
done

mkdir -p "$stage/package/evaluator"
go run "github.com/goccy/wasm2go/cmd/wasm2go@$2" -pure \
    -i "$dist/quint.wasm" -o "$stage/package/quint.go" \
    -pkg quintwasm2go -import github.com/sivchari/quintwasm2go
go run "github.com/goccy/wasm2go/cmd/wasm2go@$2" -pure \
    -i "$dist/evaluator.wasm" -out-dir "$stage/package/evaluator" \
    -pkg evaluator -import github.com/sivchari/quintwasm2go/evaluator
(
    cd "$stage/package"
    export LC_ALL=C
    find . -type f | sed 's|^./||' | sort | xargs shasum -a 256 > "$stage/generated.sha256"
)
if test -f generated.sha256; then
    shasum -a 256 -c generated.sha256 >/dev/null
    while read -r digest file; do
        if ! test -f "$stage/package/$file"; then
            echo "Obsolete generated file: $file. Review before updating." >&2
            exit 1
        fi
    done < generated.sha256
fi
cp -R "$stage/package/"* .
cp "$stage/generated.sha256" .

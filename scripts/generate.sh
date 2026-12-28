#!/bin/sh
set -eu

stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
gh release download "$1" --repo sivchari/quint-wasm --dir "$stage" \
    --pattern quint.wasm --pattern SHA256SUMS

(
    cd "$stage"
    shasum -a 256 -c SHA256SUMS
)
shasum -a 256 "$stage/quint.wasm" | awk '{print $1}' | cmp - quint.wasm.sha256

mkdir "$stage/package"
go run "github.com/goccy/wasm2go/cmd/wasm2go@$2" -pure \
    -i "$stage/quint.wasm" -o "$stage/package/quint.go" \
    -pkg quintwasm2go -import github.com/sivchari/quintwasm2go
(
    cd "$stage/package"
    export LC_ALL=C
    shasum -a 256 * > "$stage/generated.sha256"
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
cp "$stage/package/"* .
cp "$stage/generated.sha256" .

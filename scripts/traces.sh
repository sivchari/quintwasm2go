#!/bin/sh
set -eu
cd compat/testdata
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
for model in counter pick; do
    status=0
    quint run "$model.qnt" --backend=typescript --seed=42 --mbt \
        --max-samples=1 --max-steps=3 --out-itf="$stage/$model.json" || status=$?
    case "$model:$status" in
        counter:0|pick:1) ;;
        *) exit 1 ;;
    esac
    jq -e '{status: .["#meta"].status, vars, states}' "$stage/$model.json" > "$model.json"
done

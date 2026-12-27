#!/usr/bin/env bash
# Copyright 2026 Vlad-Andrei Minciunescu
# SPDX-License-Identifier: Apache-2.0
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
out="$here/dist"
version="$("$here/version.sh" "$here")"
commit="$(git -C "$here" describe --tags --always --dirty 2>/dev/null || echo unknown)"
build="$(printf '%s' "$commit" | tr -c 'A-Za-z0-9._-' '-')"

rm -rf "$out"
mkdir -p "$out"
cp -R "$here/web/." "$out/"

goroot="$(go env GOROOT)"
runtime="$goroot/lib/wasm/wasm_exec.js"
if [ ! -f "$runtime" ]; then
  runtime="$goroot/misc/wasm/wasm_exec.js"
fi
cp "$runtime" "$out/wasm_exec.js"

(cd "$here" && GOOS=js GOARCH=wasm go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$out/svgsanitize.wasm" ./wasm)

sed -i "s/__BUILD__/$build/g" "$out/index.html"

echo "built $version ($commit) into $out"

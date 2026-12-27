#!/usr/bin/env bash
# Copyright 2026 Vlad-Andrei Minciunescu
# SPDX-License-Identifier: Apache-2.0
set -euo pipefail

repo="${1:-.}"
long="$(git -C "$repo" describe --tags --always --dirty 2>/dev/null || echo unknown)"
tag="$(git -C "$repo" describe --tags --abbrev=0 2>/dev/null || true)"
library=(':(top,glob)*.go' ':(top)go.mod' ':(top,exclude,glob)*_test.go')

if [ -n "$tag" ] && git -C "$repo" diff --quiet "$tag" -- "${library[@]}"; then
  echo "$tag"
else
  echo "$long"
fi

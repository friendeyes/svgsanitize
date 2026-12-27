#!/usr/bin/env bash
# Copyright 2026 Vlad-Andrei Minciunescu
# SPDX-License-Identifier: Apache-2.0
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

shows() {
  local got
  got="$("$here/version.sh" "$work")"
  # shellcheck disable=SC2254
  case "$got" in
    $2) echo "ok: $1 shows $got" ;;
    *)
      echo "FAIL: $1 shows $got, want $2"
      exit 1
      ;;
  esac
}

git init -q "$work"
cd "$work"
git config user.name test
git config user.email test@example.com
git config commit.gpgsign false
git config core.autocrlf false
git config tag.gpgsign false

printf 'package a\n' >a.go
printf 'module a\n' >go.mod
mkdir playground
echo page >playground/index.html
git add -A
git commit -qm one
shows "a repository with no tag" "[0-9a-f][0-9a-f][0-9a-f][0-9a-f]*"

git tag v1.2.3
shows "the tagged commit" "v1.2.3"

echo more >playground/index.html
git commit -qam two
shows "a later commit that changes only the page" "v1.2.3"

printf 'package a\n\nfunc T() {}\n' >a_test.go
git add -A
git commit -qm three
shows "a later commit that changes only a test" "v1.2.3"

printf 'package a\n\nvar X = 1\n' >a.go
shows "a library change not committed yet" "v1.2.3-2-g*-dirty"

git commit -qam four
shows "a library change after the tag" "v1.2.3-3-g*"

git tag v1.2.4
shows "the next tag" "v1.2.4"

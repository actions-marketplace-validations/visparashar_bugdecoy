#!/usr/bin/env bash
# Runs one example end to end: a base commit, a change with a weak
# agent-written test, the check, the agent's stronger test, and the re-check.
#
#   scripts/demo.sh go|rust|python|typescript|java-maven|java-gradle
#
# The example is copied to a temporary git repository; nothing in this
# repository is modified. Set BUGDECOY to use an existing binary.
set -euo pipefail

example="${1:?usage: scripts/demo.sh <example>}"
repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
src="$repo_root/examples/$example"
[[ -d "$src/base" ]] || { echo "no such example: $example" >&2; exit 1; }

bin="${BUGDECOY:-}"
if [[ -z "$bin" ]]; then
  bin="$(mktemp -d)/bugdecoy"
  (cd "$repo_root" && go build -o "$bin" ./cmd/bugdecoy)
fi

work="$(mktemp -d)"
trap '[[ -n "${KEEP:-}" ]] || rm -rf "$work"' EXIT
"$repo_root/scripts/sample.sh" "$example" "$work"
cd "$work"

echo "### 1. Check the change (weak agent-written test)"
echo
set +e
"$bin" run --base main~1 --quiet
echo
echo "### 2. The agent adds a real test, then re-checks"
echo
cp -R "$src/agent-fix/." "$work/"
"$bin" verify --quiet
code=$?
set -e
echo
echo "verify exit code: $code"
exit "$code"

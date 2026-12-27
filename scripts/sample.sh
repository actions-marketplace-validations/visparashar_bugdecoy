#!/usr/bin/env bash
# Makes a small git repository from one of the examples, as a pull request
# would leave it: old code on the first commit, and on the second new code
# with a weak agent-written test.
#
#   scripts/sample.sh go|rust|python|typescript|java-maven|java-gradle <empty directory>
set -euo pipefail

example="${1:?usage: scripts/sample.sh <example> <directory>}"
work="${2:?usage: scripts/sample.sh <example> <directory>}"
src="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/examples/$example"
[[ -d "$src/base" ]] || { echo "no such example: $example" >&2; exit 1; }

# A throwaway identity, so this never uses or changes your git config.
export GIT_AUTHOR_NAME=demo GIT_AUTHOR_EMAIL=demo@example.invalid
export GIT_COMMITTER_NAME=demo GIT_COMMITTER_EMAIL=demo@example.invalid

mkdir -p "$work"
work="$(cd "$work" && pwd)" # it may be given relative to here
cp -R "$src/base/." "$work/"
cd "$work"
git init -q -b main
if [[ -f package.json ]]; then
  npm install --no-audit --no-fund --loglevel=error >/dev/null
fi
git add -A
git commit -q -m "base: existing code with its old tests"

cp -R "$src/change/." "$work/"
git add -A
git commit -q -m "feature: new code with an agent-written test"

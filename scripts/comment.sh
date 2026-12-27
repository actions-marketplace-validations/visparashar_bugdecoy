#!/usr/bin/env bash
# Puts the report on the pull request as one comment, and updates that comment
# on later runs instead of adding another. Used by action.yml.
#
#   REPORT=report.md ESCAPED=2 CODE=0 WHERE=. GH_TOKEN=... scripts/comment.sh
#
# A report nobody can post is no reason to fail the check, so every problem
# here ends in a warning.
set -euo pipefail

skip() { echo "$1"; exit 0; }
warn() { echo "::warning title=bugdecoy::$1"; exit 0; }

pr="$(jq -r '.pull_request.number // empty' "$GITHUB_EVENT_PATH")"
[[ -n "$pr" ]] || skip "Not a pull request, so there is nothing to comment on."

# One comment for each project in the repository.
marker="<!-- bugdecoy: ${WHERE//[^A-Za-z0-9_.\/-]/_} -->"
comments="repos/$GITHUB_REPOSITORY/issues/$pr/comments"

# Only a comment made by a bot is ours to change; anyone can type the marker.
old="$(gh api --paginate "$comments?per_page=100" |
  jq -r --arg marker "$marker" '.[] | select(.user.type == "Bot" and (.body | startswith($marker))) | .id' |
  head -n 1)" || warn "The comments could not be read. The report is in the job summary."

if [[ -z "$old" && "${ESCAPED:-0}" == 0 && "${CODE:-0}" == 0 ]]; then
  skip "Nothing escaped, so no comment is needed."
fi

# GitHub refuses a comment of more than 65,536 characters.
body="$(mktemp)"
{
  echo "$marker"
  head -c 60000 "$REPORT" | iconv -c -f utf-8 -t utf-8 2> /dev/null || true # a character may be cut in half
  if (($(wc -c < "$REPORT") > 60000)); then
    printf '\n\n*The report was cut here. All of it is in the summary of the workflow run.*\n'
  fi
} > "$body"

if [[ -n "$old" ]]; then
  gh api -X PATCH "repos/$GITHUB_REPOSITORY/issues/comments/$old" -F "body=@$body" --silent ||
    warn "The comment could not be updated. The report is in the job summary."
  echo "Updated the comment."
else
  gh api -X POST "$comments" -F "body=@$body" --silent ||
    warn "The comment could not be added: the job needs 'pull-requests: write', which pull requests from forks do not get. The report is in the job summary."
  echo "Added a comment."
fi

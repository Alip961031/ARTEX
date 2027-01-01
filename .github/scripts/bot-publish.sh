#!/usr/bin/env bash
set -euo pipefail

number="${DRAFT_NUMBER:-}"
comment="${DRAFT_COMMENT:-}"
labels="${DRAFT_LABELS:-}"
FOOTER='---
🤖 automated reply from the repo bot, reviewed by a maintainer. Ping me in any comment with `@artex-bot`.'

[[ "$number" =~ ^[1-9][0-9]*$ ]] || { echo "Invalid issue or pull request number" >&2; exit 1; }
[[ -n "$comment" || -n "$labels" ]] || { echo "Nothing to publish" >&2; exit 1; }
if [[ -n "$labels" ]]; then
  [[ "$labels" =~ ^(bug|question|feature|P1|P2|P3)(,(bug|question|feature|P1|P2|P3))*$ ]] || {
    echo "Invalid labels; use comma-separated existing bot labels" >&2
    exit 1
  }
fi

if [[ -n "$labels" ]]; then
  gh issue edit "$number" --add-label "$labels"
fi
if [[ -n "$comment" ]]; then
  printf '%s\n\n%s\n' "$comment" "$FOOTER" | gh issue comment "$number" --body-file -
fi

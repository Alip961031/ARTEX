#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

tmp=$(mktemp -d)
trap 'rm -f "$tmp/install.sh" "$tmp/dirname" "$tmp/uname"; rmdir "$tmp"' EXIT
cp install.sh "$tmp/install.sh"
ln -s "$(command -v dirname)" "$tmp/dirname"
ln -s "$(command -v uname)" "$tmp/uname"

if output=$(printf '1\n' | PATH="$tmp" /bin/bash "$tmp/install.sh" 2>&1); then
  echo "installer succeeded without Docker" >&2
  exit 1
fi
case "$output" in
  *"Docker not detected; install Docker and Compose separately"*) ;;
  *) echo "installer did not explain how to install Docker" >&2; exit 1 ;;
esac

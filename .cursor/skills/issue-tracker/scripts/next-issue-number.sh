#!/usr/bin/env bash
set -euo pipefail

DIR="${1:-issue-tracker}"
mkdir -p "$DIR"

max=0
shopt -s nullglob
for f in "$DIR"/ISSUE-*.md; do
  num=$(basename "$f" .md | sed -E 's/^ISSUE-0*([0-9]+)$/\1/')
  if [[ "$num" =~ ^[0-9]+$ ]] && (( num > max )); then
    max=$num
  fi
done

printf 'ISSUE-%03d\n' $((max + 1))

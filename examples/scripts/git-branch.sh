#!/bin/sh
# @termcast.title Current Git Branch
# @termcast.description Show the current Git branch or detached commit
# @termcast.mode inline
# @termcast.icon 🌿
set -eu

if ! command -v git >/dev/null 2>&1; then
  printf 'git is not installed.\n' >&2
  exit 1
fi

branch=$(git rev-parse --abbrev-ref HEAD 2>/dev/null) || {
  printf 'Not inside a Git repository.\n' >&2
  exit 1
}
if [ "$branch" = "HEAD" ]; then
  branch=$(git rev-parse --short HEAD)
fi
printf '%s\n' "$branch"

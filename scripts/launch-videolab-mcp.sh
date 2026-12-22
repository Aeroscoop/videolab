#!/usr/bin/env bash
# MCP stdio must remain clean; never build or print update progress here.
set -eu
root=$(readlink -f "$HOME/.local/lib/videolab") || root="$HOME/.local/lib/videolab"
release=$(readlink -f "$root/current") || release=
if [[ "$release" != "$root/releases/"* || ! -x "$release/videolab" || ! -x "$release/videolab-mcp" ]]; then
  echo "VideoLab MCP: start VideoLab eenmaal om een werkende release te installeren." >&2
  exit 1
fi
export PATH="$PATH:$release/tools"
exec "$release/videolab-mcp" "$@"

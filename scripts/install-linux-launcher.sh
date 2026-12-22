#!/usr/bin/env bash
# One-time migration. Preserve launchers and desktop entries as backups.
set -euo pipefail
umask 077
here=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
bin="$HOME/.local/bin"
root="$HOME/.local/lib/videolab"
apps="${XDG_DATA_HOME:-$HOME/.local/share}/applications"
desktop=$(xdg-user-dir DESKTOP 2>/dev/null || printf '%s/Desktop' "$HOME")
mkdir -p "$bin" "$root/launcher-backup" "$apps"
backup=$(mktemp -d "$root/launcher-backup/migration.XXXXXXXX")
replace() {
  local from=$1 to=$2 mode=$3 name=$4 tmp
  if [[ -e "$to" || -L "$to" ]]; then cp -a -- "$to" "$backup/$name"; fi
  tmp=$(mktemp "$(dirname "$to")/.videolab.XXXXXXXX")
  install -m "$mode" "$from" "$tmp"
  mv -Tf -- "$tmp" "$to"
}
replace "$here/launch-videolab.sh" "$bin/videolab" 755 videolab
replace "$here/launch-videolab-mcp.sh" "$bin/videolab-mcp" 755 videolab-mcp
# Keep the custom icon and other settings in existing desktop entries.
# Exec is a quoted Desktop Entry argument; escape reserved characters.
execpath="$bin/videolab"
execpath=${execpath//\\/\\\\}
execpath=${execpath//\"/\\\"}
execpath=${execpath//\$/\\\$}
execpath=${execpath//\`/\\\`}
execpath=${execpath//%/%%}
migrate_entry() {
  local target=$1 mode=$2 name=$3 input tmp
  input="$target"
  if [[ ! -f "$input" ]]; then input="$here/videolab.desktop.example"; fi
  tmp=$(mktemp "$backup/entry.XXXXXXXX")
  # Update only the main Desktop Entry section, not any secondary actions.
  EXEC_LINE="Exec=\"$execpath\"" awk '
    /^\[/ { main=($0=="[Desktop Entry]") }
    main && /^Exec=/ { print ENVIRON["EXEC_LINE"]; next }
    main && /^Terminal=/ { print "Terminal=false"; next }
    main && /^Path=/ { next }
    { print }
  ' "$input" >"$tmp"
  replace "$tmp" "$target" "$mode" "$name"
}
migrate_entry "$apps/videolab.desktop" 644 menu.desktop
if [[ -n "$desktop" && "$desktop" != "$HOME" && -f "$desktop/videolab.desktop" ]]; then
  migrate_entry "$desktop/videolab.desktop" 755 desktop.desktop
fi
printf 'VideoLab-launcher geïnstalleerd: %s\nBack-ups: %s\nStart VideoLab via het menu of %s.\n' "$bin/videolab" "$backup" "$bin/videolab"

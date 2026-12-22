#!/usr/bin/env bash
# Real Git commits and Go builds in a temporary HOME. Only network transport
# is substituted with a local fixture; no real user checkout is touched.
set -euo pipefail
project=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
export REAL_GIT=$(command -v git)
export REAL_GO=$(command -v go)
export FIXTURE="$tmp/upstream.git" BUILD_LOG="$tmp/builds"
export GOCACHE="${GOCACHE:-$(go env GOCACHE)}"
export HOME="$tmp/home" XDG_DATA_HOME="$tmp/data" XDG_STATE_HOME="$tmp/state" XDG_CONFIG_HOME="$tmp/config"
unset DISPLAY WAYLAND_DISPLAY GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_COMMON_DIR
mkdir -p "$HOME/Desktop" "$XDG_CONFIG_HOME" "$tmp/bin" "$tmp/source/cmd/videolab-mcp" "$XDG_DATA_HOME/applications"
touch "$BUILD_LOG"
"$REAL_GIT" init -q -b main "$tmp/source"
"$REAL_GIT" init -q --bare "$FIXTURE"
"$REAL_GIT" -C "$tmp/source" config user.name Tester
"$REAL_GIT" -C "$tmp/source" config user.email tester@example.invalid
"$REAL_GIT" -C "$tmp/source" remote add origin "$FIXTURE"
cat >"$tmp/source/go.mod" <<'MOD'
module github.com/Aeroscoop/videolab

go 1.25.0
MOD
commit() {
  local marker=$1
  printf 'package main\nimport "fmt"\nfunc main(){fmt.Println("%s")}\n' "$marker" >"$tmp/source/main.go"
  printf 'package main\nimport "fmt"\nfunc main(){fmt.Println("mcp-%s")}\n' "$marker" >"$tmp/source/cmd/videolab-mcp/main.go"
  "$REAL_GIT" -C "$tmp/source" add .
  "$REAL_GIT" -C "$tmp/source" commit -qm "$marker"
  "$REAL_GIT" -C "$tmp/source" push -q origin main
  "$REAL_GIT" -C "$tmp/source" rev-parse HEAD
}
cat >"$tmp/bin/git" <<'SH'
#!/usr/bin/env bash
set -e
args=("$@")
for i in "${!args[@]}"; do
  if [[ "${args[i]}" == fetch ]]; then
    [[ "${FAIL_FETCH:-0}" == 0 ]] || exit 42
    for j in "${!args[@]}"; do
      if [[ "${args[j]}" == origin ]]; then args[j]="$FIXTURE"; fi
    done
    break
  fi
done
exec "$REAL_GIT" "${args[@]}"
SH
cat >"$tmp/bin/go" <<'SH'
#!/usr/bin/env bash
set -e
if [[ "$1" == build ]]; then
  printf '%s\n' "$*" >>"$BUILD_LOG"
  if [[ "${FAIL_BUILD:-0}" == 1 && "${*: -1}" == ./cmd/videolab-mcp ]]; then exit 43; fi
fi
exec "$REAL_GO" "$@"
SH
# Keep this test independent of a machine-wide FFmpeg install.
for tool in ffmpeg ffprobe; do printf '#!/bin/sh\necho fixture\n' >"$tmp/bin/$tool"; done
chmod +x "$tmp/bin/"*
export PATH="$tmp/bin:$PATH"

# Old launcher, old release, and old desktop entries.
root="$HOME/.local/lib/videolab"
mkdir -p "$root/releases/legacy/tools" "$HOME/.local/bin"
for f in videolab videolab-mcp; do
  printf '#!/bin/sh\necho legacy\n' >"$root/releases/legacy/$f"
  cp "$root/releases/legacy/$f" "$HOME/.local/bin/$f"
  chmod +x "$root/releases/legacy/$f" "$HOME/.local/bin/$f"
done
printf 'keep private tools\n' >"$root/releases/legacy/tools/fixture"
ln -s releases/legacy "$root/current"
cat >"$HOME/Desktop/videolab.desktop" <<DESK
[Desktop Entry]
Type=Application
Name=VideoLab
Exec=$HOME/development/start.sh
Icon=/custom/icon.svg
Terminal=true
Path=$HOME/development
DESK
cp "$HOME/Desktop/videolab.desktop" "$XDG_DATA_HOME/applications/videolab.desktop"
bash "$project/scripts/install-linux-launcher.sh"
launcher="$HOME/.local/bin/videolab"
mcp="$HOME/.local/bin/videolab-mcp"
grep -Fx "Exec=\"$launcher\"" "$HOME/Desktop/videolab.desktop"
grep -Fx 'Icon=/custom/icon.svg' "$HOME/Desktop/videolab.desktop"
grep -Fx 'Terminal=false' "$XDG_DATA_HOME/applications/videolab.desktop"
test -f "$(find "$root/launcher-backup" -name desktop.desktop -print -quit)"
[[ "$(FAIL_FETCH=1 "$launcher")" == legacy ]]

# A dirty developer repo on a feature branch must remain unchanged.
sha1=$(commit one)
"$REAL_GIT" clone -q --branch main "$FIXTURE" "$HOME/development"
"$REAL_GIT" -C "$HOME/development" switch -qc feature
printf '\n// local work\n' >>"$HOME/development/main.go"
printf 'untracked\n' >"$HOME/development/notes"
before=$("$REAL_GIT" -C "$HOME/development" status --porcelain=v1 -b)
hashes=$(sha256sum "$HOME/development/main.go" "$HOME/development/notes")
[[ "$(cd "$HOME/development" && "$launcher")" == one ]]
[[ "$(cat "$root/current/commit")" == "$sha1" ]]
[[ "$(cat "$root/current/tools/fixture")" == 'keep private tools' ]]
[[ "$(wc -l <"$BUILD_LOG")" == 2 ]]
[[ "$("$mcp")" == mcp-one ]]
[[ "$("$launcher")" == one ]]
[[ "$(wc -l <"$BUILD_LOG")" == 2 ]]
release1=$(readlink -f "$root/current")
sha2=$(commit two)
[[ "$(FAIL_BUILD=1 "$launcher")" == one ]]
[[ "$(readlink -f "$root/current")" == "$release1" ]]
[[ "$("$mcp")" == mcp-one ]]
[[ "$(FAIL_FETCH=1 "$launcher")" == one ]]
[[ "$("$launcher" --offline)" == one ]]
[[ "$("$launcher")" == two ]]
[[ "$(cat "$root/current/commit")" == "$sha2" ]]
[[ "$("$mcp")" == mcp-two && -x "$release1/videolab" ]]
[[ -x "$root/releases/legacy/videolab" ]]
[[ "$("$REAL_GIT" -C "$HOME/development" status --porcelain=v1 -b)" == "$before" ]]
[[ "$(sha256sum "$HOME/development/main.go" "$HOME/development/notes")" == "$hashes" ]]

# A held lock prevents both builds and another start.
exec 8>"$XDG_DATA_HOME/videolab-updater/update.lock"
flock -n 8
count=$(wc -l <"$BUILD_LOG")
[[ -z "$("$launcher")" ]]
[[ "$(wc -l <"$BUILD_LOG")" == "$count" ]]
flock -u 8
exec 8>&-

# A changed origin is refused rather than silently trusted.
"$REAL_GIT" --git-dir="$XDG_DATA_HOME/videolab-updater/origin.git" remote set-url origin https://example.invalid/wrong.git
[[ "$("$launcher")" == two ]]
grep -q 'update geweigerd' "$XDG_STATE_HOME/videolab-updater/update.log"
# First installation with no network must fail clearly.
if HOME="$tmp/empty" XDG_DATA_HOME="$tmp/empty-data" XDG_STATE_HOME="$tmp/empty-state" FAIL_FETCH=1 "$launcher"; then
  echo 'expected first install to fail' >&2; exit 1
fi
grep -q 'Nog geen werkende installatie' "$tmp/empty-state/videolab-updater/update.log"
printf '\nAll Linux launcher integration tests passed.\n'

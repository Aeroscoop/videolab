#!/usr/bin/env bash
# Daily production launcher. Never operates on a developer checkout.
set -uo pipefail

export PATH="$PATH:/usr/local/go/bin:$HOME/go/bin"
export GIT_TERMINAL_PROMPT=0
export GOWORK=off
# A launcher started from a Git hook or another repository must be isolated.
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_COMMON_DIR

root="$HOME/.local/lib/videolab"
data="${XDG_DATA_HOME:-$HOME/.local/share}/videolab-updater"
state="${XDG_STATE_HOME:-$HOME/.local/state}/videolab-updater"
repo="$data/origin.git"
remote=https://github.com/Aeroscoop/videolab.git
log="$state/update.log"
stage=
linkdir=
update_only=false
offline=false
case "${1:-}" in
  --update-only) update_only=true; shift ;;
  --offline) offline=true; shift ;;
esac

message() {
  printf 'VideoLab: %s\n' "$*" >&2
  if [[ -d "$state" ]]; then printf '%s %s\n' "$(date -Is)" "$*" >>"$log"; fi
  if [[ -n "${DISPLAY:-}${WAYLAND_DISPLAY:-}" ]] && command -v notify-send >/dev/null; then
    timeout 3s notify-send -a VideoLab "VideoLab" "$*" >/dev/null 2>&1 || :
  fi
}
fatal() {
  message "$*"
  if [[ -n "${DISPLAY:-}${WAYLAND_DISPLAY:-}" && ! -t 2 ]] && command -v zenity >/dev/null; then
    zenity --error --title=VideoLab --text="$*"$'\n\nLog: '"$log" 2>/dev/null || :
  fi
  exit 1
}
cleanup() {
  if [[ -n "$stage" ]]; then rm -rf -- "$stage"; fi
  if [[ -n "$linkdir" ]]; then rm -rf -- "$linkdir"; fi
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
umask 077
mkdir -p "$root/releases" "$data" "$state" || fatal "Kan de installatiemappen niet openen."
root=$(readlink -f "$root") || fatal "Kan installatiemap niet herleiden."
command -v flock >/dev/null || fatal "flock ontbreekt (installeer util-linux)."
exec 9>"$data/update.lock" || fatal "Kan updatevergrendeling niet openen."
if ! flock -n 9; then
  # Do not let a second launcher either build or start while the first updates.
  message "Een andere VideoLab-start controleert of bouwt al."
  exit 0
fi
: >"$log" || fatal "Kan het updatelog niet schrijven."

# Bind both binaries and optional private FFmpeg tools to one resolved release.
active_release() {
  local resolved
  resolved=$(readlink -f "$root/current") || return 1
  [[ "$resolved" == "$root/releases/"* && -f "$resolved/videolab" && -x "$resolved/videolab" &&
     -f "$resolved/videolab-mcp" && -x "$resolved/videolab-mcp" ]] || return 1
  printf '%s\n' "$resolved"
}
active_commit() {
  local dir=$1
  if [[ -r "$dir/commit" ]]; then cat "$dir/commit"; else basename "$dir"; fi
}

update() {
  local sha current dest tool
  for tool in git timeout tar go; do
    command -v "$tool" >/dev/null || { message "$tool ontbreekt."; return 1; }
  done
  if [[ ! -e "$repo" ]]; then
    git init --bare --quiet "$repo" >>"$log" 2>&1 || return 1
    git --git-dir="$repo" remote add origin "$remote" >>"$log" 2>&1 || return 1
  fi
  # Refuse an unexpected repository/redirect configured in the managed store.
  [[ "$(git --git-dir="$repo" rev-parse --is-bare-repository 2>>"$log")" == true &&
     "$(git --git-dir="$repo" config --get remote.origin.url 2>>"$log")" == "$remote" &&
     "$(git --git-dir="$repo" remote get-url origin 2>>"$log")" == "$remote" ]] ||
    { message "Onverwachte managed Git-opslag of origin-URL; update geweigerd."; return 1; }
  message "Controleren op nieuwe main-versie…"
  timeout --kill-after=5s 25s git --git-dir="$repo" -c http.followRedirects=false \
    fetch --no-tags --force origin '+refs/heads/main:refs/remotes/origin/main' >>"$log" 2>&1 ||
    { message "GitHub niet bereikbaar of ophalen mislukt (maximaal 30 s)."; return 1; }
  sha=$(git --git-dir="$repo" rev-parse --verify 'refs/remotes/origin/main^{commit}' 2>>"$log") || return 1
  [[ "$sha" =~ ^[0-9a-f]{40}$ ]] || { message "Ongeldige main-commit."; return 1; }
  current=$(active_release || :)
  if [[ -n "$current" && "$(active_commit "$current")" == "$sha" ]]; then
    message "Al bijgewerkt: ${sha:0:12}."
    return 0
  fi
  message "Nieuwe versie ${sha:0:12}; lokaal bouwen…"
  # Unique staging directory on the same filesystem as releases/current.
  stage=$(mktemp -d "$root/.build.XXXXXXXX") || return 1
  mkdir "$stage/src" "$stage/release" || return 1
  git --git-dir="$repo" archive --format=tar "$sha" 2>>"$log" |
    tar -xf - -C "$stage/src" >>"$log" 2>&1 || return 1
  [[ -f "$stage/src/go.mod" ]] || return 1
  # The source snapshot is exactly the fetched commit, without Git worktree
  # state or untracked files. Do not run go mod tidy or alter go.mod.
  (cd "$stage/src" &&
    CGO_ENABLED=1 go build -mod=readonly -buildvcs=false -tags production,webkit2_41 -o "$stage/release/videolab" . &&
    go build -mod=readonly -buildvcs=false -o "$stage/release/videolab-mcp" ./cmd/videolab-mcp
  ) >>"$log" 2>&1 || { message "Lokale build mislukt (zie log)."; return 1; }
  if [[ -n "$current" && -d "$current/tools" ]]; then
    cp -aL "$current/tools" "$stage/release/tools" >>"$log" 2>&1 || return 1
  fi
  # Both outputs must be executables with the expected Go entrypoint.
  for tool in videolab videolab-mcp; do
    [[ -s "$stage/release/$tool" && -x "$stage/release/$tool" ]] || return 1
  done
  go version -m "$stage/release/videolab" 2>>"$log" |
    grep -E '^[[:space:]]*path[[:space:]]+github.com/Aeroscoop/videolab$' >/dev/null || return 1
  go version -m "$stage/release/videolab-mcp" 2>>"$log" |
    grep -E '^[[:space:]]*path[[:space:]]+github.com/Aeroscoop/videolab/cmd/videolab-mcp$' >/dev/null || return 1
  if command -v ldd >/dev/null; then
    local dependencies
    dependencies=$(LC_ALL=C ldd "$stage/release/videolab" 2>&1) || :
    printf '%s\n' "$dependencies" >>"$log"
    if grep -q "not found" <<<"$dependencies"; then
      message "Een bibliotheek voor VideoLab ontbreekt; nieuwe release niet geactiveerd."; return 1
    fi
  fi
  for tool in ffmpeg ffprobe; do
    PATH="$PATH:$stage/release/tools" timeout 10s "$tool" -version >>"$log" 2>&1 ||
      { message "$tool ontbreekt of werkt niet; nieuwe release niet geactiveerd."; return 1; }
  done
  printf '%s\n' "$sha" >"$stage/release/commit" || return 1
  dest="$root/releases/$sha-$(basename "$stage")"
  [[ ! -e "$dest" ]] || return 1
  mv -T -- "$stage/release" "$dest" || return 1
  # Rename a new symlink over current in a single atomic operation.
  # Never remove any prior release; running MCP processes keep their version.
  linkdir=$(mktemp -d "$root/.activate.XXXXXXXX") || return 1
  ln -s "releases/$(basename "$dest")" "$linkdir/current" || return 1
  mv -Tf -- "$linkdir/current" "$root/current" || return 1
  message "Versie ${sha:0:12} geactiveerd."
}

ok=true
if ! $offline; then
  update || ok=false
fi
if ! $ok; then
  message "Update niet gelukt; de laatst werkende versie blijft behouden."
fi
release=$(active_release || :)
[[ -n "$release" ]] || fatal "Nog geen werkende installatie. Controleer internet, Go, FFmpeg en WebKitGTK 4.1 en start VideoLab opnieuw."
version=$(active_commit "$release")
message "Actieve versie: $version."
cleanup
stage=; linkdir=
# Release update lock before launching the application. Each invocation pins
# its resolved directory, rather than following current again during exec.
flock -u 9
exec 9>&-
if $update_only; then
  $ok && exit 0 || exit 1
fi
export PATH="$PATH:$release/tools"
exec "$release/videolab" "$@"

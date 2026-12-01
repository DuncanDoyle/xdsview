#!/usr/bin/env bash
# record-envoy.sh [--out <dir>] <envoy-version> [case ...]
#
# Records the standalone-Envoy dumps in testdata/standalone: a stock Envoy
# container per case, no control plane, xDS from the case's config/ files. Writes
# envoy/envoy-<version>/config_dump.json and server_info.json per case, or under
# --out <dir>/<case>/ (for comparing two runs).
#
# Per case, config/ holds envoy.yaml (the bootstrap), the xDS files it names, and
# expect: one "<listener> <active|warming|static>" line per listener, plus
# "lds <version>" when the case has LDS. Files in config/step2/ are moved over
# config/ once Envoy is LIVE (a listener added then can stay warming).
# The files are copied into the container, so the host keeps no temp files.
# Needs docker, curl and jq.
set -euo pipefail

out=
if [ "${1:-}" = --out ]; then out=$2; shift 2; fi
version=${1:?usage: $0 [--out <dir>] <envoy-version> [case ...]}
shift
repo=$(cd "$(dirname "$0")/.." && pwd)
image=envoyproxy/envoy:v$version
# A per-run token (PID, time, random) names the container and labels it. Cleanup removes
# only containers with this run's label, so a foreign container that shares the name is safe.
run=$$-$(date +%s)-$RANDOM$RANDOM
container=xdsview-record-$run
label=xdsview.record=$run
staged=()

# remove_ours removes the containers this run created, found by label.
remove_ours() {
  local ids
  ids=$(docker ps -aq --filter "label=$label" 2>/dev/null) || return 0
  [ -z "$ids" ] || docker rm -f $ids >/dev/null 2>&1 || true
}

cleanup() {
  remove_ours
  # Only files this run created (mktemp creates them exclusively).
  [ ${#staged[@]} -eq 0 ] || rm -f "${staged[@]}"
  return 0
}
trap cleanup EXIT
# An interrupt exits through the EXIT trap, so the container goes too.
trap 'exit 130' INT TERM

# get fetches an admin URL with a deadline, so a stalled request can't block the time limits.
get() { curl -fsS --max-time 5 "$1"; }

if [ $# -gt 0 ]; then
  cases=("$@")
else
  cases=()
  for d in "$repo"/testdata/standalone/*/; do cases+=("$(basename "$d")"); done
fi

# states prints "<listener> <state>" per listener and "lds <version>" from the dump on stdin.
states() {
  jq -r '.configs[] | select(."@type" == "type.googleapis.com/envoy.admin.v3.ListenersConfigDump") |
    ((.dynamic_listeners // [])[] | "\(.name) \(if .active_state then "active" elif .warming_state then "warming" else "other" end)"),
    ((.static_listeners // [])[] | "\(.listener.name) static"),
    (select(.version_info) | "lds \(.version_info)")' | sort
}

# wait_for polls url until jq filter f is true, for at most 60 tries.
wait_for() {
  for _ in $(seq 1 60); do
    get "$1" 2>/dev/null | jq -e "$2" >/dev/null 2>&1 && return 0
    sleep 1
  done
  echo "timed out waiting for $1 ($2)" >&2
  return 1
}

for c in "${cases[@]}"; do
  dir=$repo/testdata/standalone/$c
  [ -f "$dir/config/envoy.yaml" ] || { echo "no config for case $c" >&2; exit 1; }
  dest=${out:+$out/$c}
  dest=${dest:-$dir/envoy}/envoy-$version
  echo "case $c, Envoy $version"

  # The admin port is bound to a free loopback port; --concurrency 1 keeps server_info stable.
  docker create --name "$container" --label "$label" -p 127.0.0.1::9901 "$image" \
    -c /etc/fixture/envoy.yaml --concurrency 1 --log-level warn >/dev/null
  docker cp "$dir/config" "$container:/etc/fixture" >/dev/null
  docker start "$container" >/dev/null
  port=$(docker port "$container" 9901/tcp | head -1 | sed 's/.*://')
  admin=http://127.0.0.1:$port

  wait_for "$admin/server_info" '.state == "LIVE"'
  if [ -d "$dir/config/step2" ]; then
    # Rename within the watched directory: Envoy's file watcher reacts to a move.
    for f in "$dir"/config/step2/*; do
      docker exec -u 0 "$container" mv "/etc/fixture/step2/$(basename "$f")" "/etc/fixture/$(basename "$f")"
    done
  fi

  want=$(grep -v '^#' "$dir/config/expect" | sed '/^$/d' | sort)
  # Compare with sorted keys: Envoy writes some maps (node build metadata) in a new order per read.
  prev= norm= ok=
  for _ in $(seq 1 60); do
    norm=$(get "$admin/config_dump" 2>/dev/null | jq -S . 2>/dev/null) || norm=
    if [ -n "$norm" ] && [ "$norm" = "$prev" ] && [ "$(printf '%s' "$norm" | states)" = "$want" ]; then ok=1; break; fi
    prev=$norm
    sleep 1
  done
  if [ -z "$ok" ]; then
    echo "case $c: listener states never matched config/expect; last seen:" >&2
    [ -n "$norm" ] && printf '%s' "$norm" | states >&2
    docker logs "$container" 2>&1 | grep -E '\[(warning|error|critical)\]' | tail -5 >&2
    exit 1
  fi

  # Fetch both, write both to temp files only this run owns, then rename. Until the renames an
  # earlier recording stays whole; an interrupt between them can mix old and new, which git shows.
  info=$(get "$admin/server_info" | jq -e '{version, state, command_line_options: {concurrency: .command_line_options.concurrency}} | select(.state == "LIVE" and (.version | contains("/" + $v + "/")))' --arg v "$version")
  mkdir -p "$dest"
  # Object keys sorted (their order carries no meaning); section and list order kept.
  dumptmp=$(mktemp "$dest/.config_dump.XXXXXX")
  infotmp=$(mktemp "$dest/.server_info.XXXXXX")
  staged=("$dumptmp" "$infotmp")
  printf '%s\n' "$norm" >"$dumptmp"
  printf '%s\n' "$info" >"$infotmp"
  chmod 644 "$dumptmp" "$infotmp"
  mv "$dumptmp" "$dest/config_dump.json"
  mv "$infotmp" "$dest/server_info.json"
  staged=()
  echo "  wrote $dest"

  remove_ours
done

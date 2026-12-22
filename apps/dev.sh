#!/usr/bin/env bash
# Bash equivalent of dev.ps1 (for macOS/Linux, no PowerShell needed).
# Runs docker compose for every app in apps/ that has a docker-compose.yml
# (new apps are picked up automatically) and for the portal (../portal).
#
# Usage:
#   ./dev.sh up              # build and start every app
#   ./dev.sh up syncer       # only one app
#   ./dev.sh down            # stop every app (data is kept)
#   ./dev.sh ps              # status
#   ./dev.sh logs seller     # follow one app's logs (an app is required)
#   ./dev.sh build | config  # build images only | validate every compose file
#   ./dev.sh clean           # stop AND delete volumes (databases + files); asks first
#
# Ports: portal 8000, seller 8080, ideas 8081, syncer 8082. Needs Docker with the compose plugin.

set -u

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
COMMAND="${1:-help}"
APP="${2:-}"

# name -> directory, for every apps/<name>/docker-compose.yml plus the portal
names=()
dirs=()
for d in "$SCRIPT_DIR"/*/; do
  d="${d%/}"
  if [ -f "$d/docker-compose.yml" ]; then
    names+=("$(basename "$d")")
    dirs+=("$d")
  fi
done
PORTAL="$(dirname "$SCRIPT_DIR")/portal"
if [ -f "$PORTAL/docker-compose.yml" ]; then
  names+=("portal")
  dirs+=("$PORTAL")
fi

usage() {
  sed -n '2,15p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
  echo "Apps with a compose file: ${names[*]}"
}

case "$COMMAND" in
  up) cargs=(up -d --build) ;;
  down) cargs=(down) ;;
  build) cargs=(build) ;;
  ps) cargs=(ps) ;;
  logs) cargs=(logs -f --tail 100) ;;
  config) cargs=(config -q) ;;
  clean) cargs=(down -v) ;;
  help|-h|--help) usage; exit 0 ;;
  *) echo "Unknown command '$COMMAND'." >&2; usage; exit 1 ;;
esac

# pick the targets
target_idx=()
if [ -n "$APP" ]; then
  for i in "${!names[@]}"; do
    [ "${names[$i]}" = "$APP" ] && target_idx+=("$i")
  done
  if [ ${#target_idx[@]} -eq 0 ]; then
    echo "Unknown app '$APP'. Apps: ${names[*]}" >&2
    exit 1
  fi
else
  if [ "$COMMAND" = "logs" ]; then
    echo "logs needs an app: ./dev.sh logs <app>" >&2
    exit 1
  fi
  for i in "${!names[@]}"; do target_idx+=("$i"); done
fi

if [ "$COMMAND" = "clean" ]; then
  list=""
  for i in "${target_idx[@]}"; do list+="${names[$i]} "; done
  echo "This deletes the databases and stored files of: $list"
  read -r -p "Type yes to continue: " answer
  [ "$answer" = "yes" ] || { echo "Cancelled."; exit 0; }
fi

# a failure in one app does not stop the others
failed=()
for i in "${target_idx[@]}"; do
  name="${names[$i]}"
  echo "== $name ($COMMAND)"
  if docker compose -f "${dirs[$i]}/docker-compose.yml" "${cargs[@]}"; then
    [ "$COMMAND" = "config" ] && echo "$name: compose file OK"
  else
    failed+=("$name")
    echo "!! $name failed"
  fi
done

if [ ${#failed[@]} -gt 0 ]; then
  echo "Failed: ${failed[*]}"
  exit 1
fi

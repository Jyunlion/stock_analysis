#!/usr/bin/env bash
# Run a long command detached and wait for it in short turns.
#
# Usage: long-run.sh NAME 'COMMAND'   start COMMAND, then wait up to 230 seconds
#        long-run.sh NAME             keep waiting for the command started as NAME
#   Prints RUNNING while it runs (call again with NAME alone), then the last lines of
#   its log, and exits with its exit code. LONG_RUN_WAIT, LONG_RUN_TAIL and LONG_RUN_DIR
#   change the wait in seconds, the lines shown and the folder for logs.
set -euo pipefail

case "${1:-}" in -h|--help) sed -n '2,9p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;; esac
if [ $# -lt 1 ] || [ $# -gt 2 ] || ! [[ "$1" =~ ^[A-Za-z0-9._-]+$ ]]; then
  sed -n '2,9p' "$0" | sed 's/^# \{0,1\}//' >&2; exit 2
fi

name="$1"
dir="${LONG_RUN_DIR:-${TMPDIR:-/tmp}/long-run-$(id -u)}"
wait_seconds="${LONG_RUN_WAIT:-230}"
mkdir -p "$dir"
run="$dir/$name"

running() { [ -f "$run.pid" ] && [ ! -f "$run.exit" ] && kill -0 "$(cat "$run.pid")" 2>/dev/null; }

if [ $# -eq 2 ]; then
  if running; then echo "REFUSED: $name is still running" >&2; exit 2; fi
  rm -f "$run.exit" "$run.pid"
  set -m
  nohup bash -c 'bash -c "$1"; echo $? > "$2.tmp"; mv "$2.tmp" "$2.exit"' _ "$2" "$run" > "$run.log" 2>&1 < /dev/null &
  echo $! > "$run.pid"
  set +m
fi

[ -f "$run.pid" ] || { echo "REFUSED: $name was never started" >&2; exit 2; }
deadline=$((SECONDS + wait_seconds))
while running && [ "$SECONDS" -lt "$deadline" ]; do sleep 1; done
if running; then echo "RUNNING: call again with $name alone"; exit 0; fi
[ -f "$run.exit" ] || { echo "FAILED: $name was stopped; log: $run.log"; exit 1; }
tail -n "${LONG_RUN_TAIL:-40}" "$run.log"
code="$(cat "$run.exit")"
echo "DONE: exit $code; log: $run.log"
exit "$code"

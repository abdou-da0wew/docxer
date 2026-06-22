#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BIN="$ROOT/bin"
DATA="${DATA_DIR:-$ROOT/data}"
SERVE_PID="$ROOT/serve.pid"
MCP_PID="$ROOT/mcp.pid"
LOG="$ROOT/serve.log"

cmd="${1:-help}"
shift 2>/dev/null || true

usage() {
  cat <<EOF
Usage: $0 <command> [args]

Commands:
  start [serve|mcp|all]    Start service(s) (default: all)
  stop  [serve|mcp|all]    Stop service(s) (default: all)
  restart [serve|mcp|all]  Restart service(s) (default: all)
  status                   Show status of all services
  logs                     Tail the dashboard log
  help                     Show this help

Examples:
  $0 start          # Start dashboard + MCP
  $0 start mcp      # Start MCP server only
  $0 stop           # Stop everything
  $0 status         # Check what's running
EOF
}

start_serve() {
  if [ -f "$SERVE_PID" ] && kill -0 "$(cat "$SERVE_PID")" 2>/dev/null; then
    echo "[serve] already running (PID $(cat "$SERVE_PID"))"
    return
  fi
  echo "[serve] starting..."
  DATA_DIR="$DATA" nohup "$BIN/serve" > "$LOG" 2>&1 &
  echo $! > "$SERVE_PID"
  sleep 1
  if kill -0 "$(cat "$SERVE_PID")" 2>/dev/null; then
    echo "[serve] started (PID $(cat "$SERVE_PID"))"
  else
    echo "[serve] failed to start"
    return 1
  fi
}

start_mcp() {
  echo "[mcp] MCP server is spawned by opencode on demand (stdio)."
  echo "[mcp] No persistent daemon needed."
}

stop_serve() {
  if [ -f "$SERVE_PID" ]; then
    pid=$(cat "$SERVE_PID")
    kill "$pid" 2>/dev/null && echo "[serve] stopped (PID $pid)" || echo "[serve] not running"
    rm -f "$SERVE_PID"
  else
    echo "[serve] not running"
  fi
}

stop_mcp() {
  echo "[mcp] MCP server is managed by opencode — stop it via opencode config."
}

status_serve() {
  if [ -f "$SERVE_PID" ] && kill -0 "$(cat "$SERVE_PID")" 2>/dev/null; then
    echo "[serve] RUNNING (PID $(cat "$SERVE_PID"))"
  else
    echo "[serve] STOPPED"
  fi
}

status_mcp() {
  echo "[mcp] SPAWNED by opencode on demand (stdio)"
}

case "$cmd" in
  start)
    case "${1:-all}" in
      serve) start_serve ;;
      mcp)   start_mcp ;;
      all)   start_serve; start_mcp ;;
      *)     echo "Unknown service: $1"; usage; exit 1 ;;
    esac
    ;;
  stop)
    case "${1:-all}" in
      serve) stop_serve ;;
      mcp)   stop_mcp ;;
      all)   stop_serve; stop_mcp ;;
      *)     echo "Unknown service: $1"; usage; exit 1 ;;
    esac
    ;;
  restart)
    case "${1:-all}" in
      serve) stop_serve; start_serve ;;
      mcp)   stop_mcp; start_mcp ;;
      all)   stop_serve; stop_mcp; start_serve; start_mcp ;;
      *)     echo "Unknown service: $1"; usage; exit 1 ;;
    esac
    ;;
  status)
    status_serve
    status_mcp
    # Check if opencode has the MCP registered
    if [ -f "$ROOT/../../opencode.json" ] || [ -f "$ROOT/../../.opencode/opencode.json" ]; then
      echo "[opencode] config found — MCP server will be loaded on opencode restart"
    fi
    ;;
  logs)
    tail -f "$LOG" 2>/dev/null || echo "No log file at $LOG"
    ;;
  help|*)
    usage
    ;;
esac

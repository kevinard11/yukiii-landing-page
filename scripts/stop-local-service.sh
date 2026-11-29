#!/bin/sh
set -u

service_name=$1
service_dir=$2
port=$3
pid_file_relative=$4
process_marker=$5
project_root=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
expected_cwd="$project_root/$service_dir"
pid_file="$project_root/$pid_file_relative"
failed=0
found=0

# Memastikan PID yang akan dihentikan benar-benar milik service di folder project ini.
process_belongs_to_service() {
  pid=$1

  if command -v lsof >/dev/null 2>&1; then
    process_cwd=$(lsof -a -p "$pid" -d cwd -Fn 2>/dev/null | sed -n 's/^n//p' | head -n 1)
    [ "$process_cwd" = "$expected_cwd" ]
    return $?
  fi

  process_command=$(ps -p "$pid" -o command= 2>/dev/null || true)
  case "$process_command" in
    *"$process_marker"*) return 0 ;;
    *) return 1 ;;
  esac
}

# Memeriksa apakah suatu proses masih hidup tanpa mengirim sinyal penghentian.
process_exists() {
  pid=$1
  if command -v lsof >/dev/null 2>&1; then
    lsof -a -p "$pid" >/dev/null 2>&1
  else
    kill -0 "$pid" 2>/dev/null
  fi
}

# Menghentikan PID hanya setelah identitas prosesnya lolos pemeriksaan keamanan.
stop_pid() {
  pid=$1
  source=$2

  case "$pid" in
    ''|*[!0-9]*)
      echo "$service_name: PID tidak valid: $pid" >&2
      failed=1
      return
      ;;
  esac

  if ! process_exists "$pid"; then
    return
  fi

  if ! process_belongs_to_service "$pid"; then
    if [ "$source" = pidfile ]; then
      echo "$service_name: PID $pid tidak cocok dengan proses project; tidak dihentikan." >&2
      failed=1
    fi
    return
  fi

  found=1
  if ! kill -TERM "$pid" 2>/dev/null; then
    echo "$service_name: gagal mengirim sinyal berhenti ke PID $pid." >&2
    failed=1
    return
  fi

  attempt=0
  while process_exists "$pid" && [ "$attempt" -lt 10 ]; do
    sleep 1
    attempt=$((attempt + 1))
  done

  if process_exists "$pid"; then
    kill -KILL "$pid" 2>/dev/null || true
    attempt=0
    while process_exists "$pid" && [ "$attempt" -lt 3 ]; do
      sleep 1
      attempt=$((attempt + 1))
    done
  fi

  if process_exists "$pid"; then
    echo "$service_name: PID $pid masih berjalan setelah dicoba dihentikan." >&2
    failed=1
  else
    echo "$service_name: PID $pid sudah berhenti."
  fi
}

if [ -f "$pid_file" ]; then
  saved_pid=$(cat "$pid_file")
  stop_pid "$saved_pid" pidfile
  if ! process_exists "$saved_pid" && [ "$failed" -eq 0 ]; then
    rm -f "$pid_file"
  fi
fi

if command -v lsof >/dev/null 2>&1; then
  listener_pids=$(lsof -nP -t -iTCP:"$port" -sTCP:LISTEN 2>/dev/null || true)
  for listener_pid in $listener_pids; do
    stop_pid "$listener_pid" port
  done
elif [ ! -f "$pid_file" ]; then
  echo "$service_name: lsof tidak tersedia; proses orphan di port $port tidak dapat dicari." >&2
  failed=1
fi

if [ "$failed" -ne 0 ]; then
  exit 1
fi

if [ "$found" -eq 0 ]; then
  echo "$service_name: tidak berjalan."
fi

rm -f "$pid_file"

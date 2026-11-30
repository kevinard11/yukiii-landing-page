#!/bin/sh
set -eu

# Hentikan hanya proses port-forward yang memiliki PID dan working directory project ini.
pid_file=backend/tmp/k8s-local.pid
if [ ! -f "$pid_file" ]; then
  echo 'Port-forward K3s tidak memiliki PID tersimpan.'
  exit 0
fi
pid=$(cat "$pid_file")
case "$pid" in ''|*[!0-9]*) echo 'PID K3s tidak valid.' >&2; exit 1;; esac
if ! kill -0 "$pid" 2>/dev/null; then
  rm -f "$pid_file"
  echo 'Proses K3s lokal sudah berhenti.'
  exit 0
fi
process_command=$(lsof -a -p "$pid" -d txt -Fn 2>/dev/null | sed -n 's/^n//p' | head -n 1)
process_cwd=$(lsof -a -p "$pid" -d cwd -Fn 2>/dev/null | sed -n 's/^n//p' | head -n 1)
case "$process_command" in
  */kubectl) ;;
  */sh|*/bash) echo 'Deployment masih berlangsung. Tunggu selesai sebelum menghentikan port-forward.' >&2; exit 1;;
  *) echo "PID $pid tidak cocok dengan port-forward KevInside; tidak dihentikan." >&2; exit 1;;
esac
[ "$process_cwd" = "$PWD" ] || { echo "PID $pid bukan dari folder project ini; tidak dihentikan." >&2; exit 1; }
lsof -nP -a -p "$pid" -iTCP:5174 -sTCP:LISTEN >/dev/null 2>&1 || { echo "PID $pid tidak membuka port 5174; tidak dihentikan." >&2; exit 1; }
kill "$pid"
rm -f "$pid_file"
echo 'Port-forward dihentikan. Pod tetap berjalan.'

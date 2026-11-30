#!/bin/sh
set -eu

# Proses ini menyimpan seluruh output deployment dan port-forward pada log yang sama.
# exec membuat PID tetap sama ketika shell diganti oleh proses kubectl.
if lsof -nP -iTCP:5174 -sTCP:LISTEN >/dev/null 2>&1; then
  echo 'Port 5174 sudah digunakan. Hentikan proses tersebut atau gunakan target k8s-forward secara manual.' >&2
  exit 1
fi
sh scripts/k8s-local-up.sh
config_path=${K8S_KUBECONFIG:-"$PWD/kubernetes/kubeconfig.local.yaml"}
export KUBECONFIG="$config_path"
context=$(kubectl config current-context)
printf '\nDeployment selesai. Membuka http://localhost:5174\n'
exec kubectl --context "$context" -n kevinside port-forward service/frontend 5174:5173

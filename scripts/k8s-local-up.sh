#!/bin/sh
set -eu

# Script dijalankan dari root KevInside dan mengarah ke VM Multipass yang dipilih.
vm_name=${K8S_VM_NAME:-kevinside-k3s}
node_names=${K8S_NODE_NAMES:-$vm_name}
overlay=${K8S_OVERLAY:-kubernetes/overlays/local}
config_path=${K8S_KUBECONFIG:-"$PWD/kubernetes/kubeconfig.local.yaml"}
secret_path=${K8S_SECRET_ENV_FILE:-kubernetes/secret.local.env}
umask 077

# Ambil IP VM; Pod memiliki jaringan tersendiri dan tidak menggunakan localhost Mac.
vm_ip=$(multipass info "$vm_name" --format json | python3 -c 'import json,sys; info=next(iter(json.load(sys.stdin)["info"].values())); ips=info.get("ipv4",[]); print(ips[0] if ips else "")')
[ -n "$vm_ip" ] || { echo "IP VM belum tersedia: $vm_name" >&2; exit 1; }

# Simpan kubeconfig admin di file lokal terpisah, tanpa menimpa konfigurasi default kubectl.
tmp_config=$(mktemp "${TMPDIR:-/tmp}/kevinside-kubeconfig.XXXXXX")
tmp_images=$(mktemp "${TMPDIR:-/tmp}/kevinside-images.XXXXXX")
edge_overlay=
cleanup() {
  rm -f "$tmp_config" "$tmp_images"
  if [ -n "$edge_overlay" ]; then rm -rf "$edge_overlay"; fi
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM
multipass exec "$vm_name" -- sudo cat /etc/rancher/k3s/k3s.yaml > "$tmp_config"
[ -s "$tmp_config" ] || { echo "Kubeconfig K3s kosong." >&2; exit 1; }
sed "s|https://127.0.0.1:6443|https://$vm_ip:6443|" "$tmp_config" > "$config_path"
chmod 600 "$config_path"
export KUBECONFIG="$config_path"
context=$(kubectl config current-context)
kubectl --context "$context" get nodes
# Pastikan semua node target siap sebelum image dibangun atau database disentuh.
for node in $node_names; do
  kubectl --context "$context" wait --for=condition=Ready "node/$node" --timeout=120s
done

# Credential dibuat sekali. Jangan mengganti password setelah database memiliki data.
if [ ! -f "$secret_path" ]; then
  if kubectl --context "$context" -n kevinside get secret kevinside-secrets >/dev/null 2>&1 || kubectl --context "$context" -n kevinside get pvc data-postgres-0 >/dev/null 2>&1; then
    echo "Secret lokal tidak ditemukan, tetapi database atau Secret cluster sudah ada. Pulihkan file credential lama." >&2
    exit 1
  fi
  db_password=$(openssl rand -hex 24)
  jwt_secret=$(openssl rand -hex 32)
  printf 'POSTGRES_PASSWORD=%s\nJWT_SECRET=%s\nMINIO_ACCESS_KEY=\nMINIO_SECRET_KEY=\n' "$db_password" "$jwt_secret" > "$secret_path"
  chmod 600 "$secret_path"
  echo "Credential lokal dibuat di $secret_path."
fi

# Klaster punya kunci sendiri dan menyimpannya pada Secret yang dibaca kedua replika.
if ! grep -q '^TOTP_ENCRYPTION_KEY=' "$secret_path"; then
  totp_key=$(sh scripts/totp-local-key.sh kubernetes/.totp.key)
  printf '\nTOTP_ENCRYPTION_KEY=%s\n' "$totp_key" >> "$secret_path"
  unset totp_key
fi

# Buat overlay runtime tanpa menyimpan perubahan IP dan CA ke source code.
if [ "${EDGE_VM:-0}" = 1 ]; then
  terraform_dir=${TERRAFORM_DIR:-../yukiii-terraform}
  traefik_dir=${TRAEFIK_DIR:-../yukiii-traefic}
  sh "$traefik_dir/scripts/certificates.sh"
  make -C "$terraform_dir" edge-start
  edge_ip=$(sh "$terraform_dir/scripts/vm-ip.sh" "${EDGE_VM_NAME:-yukiii-nginx}")
  wazuh_ip=$(sh "$terraform_dir/scripts/vm-ip.sh" "${WAZUH_VM_NAME:-yukiii-wazuh}")
  edge_overlay=$(mktemp -d kubernetes/overlays/.edge.XXXXXX)
  origins=$(python3 "$traefik_dir/scripts/profiles.py" origins k3s)
  vite_hosts=$(python3 "$traefik_dir/scripts/profiles.py" vite-hosts k3s)
  python3 scripts/k8s-edge-overlay.py "$edge_overlay" "$traefik_dir/runtime/pki/ca.crt" "$traefik_dir/runtime/audit-proxy.token" "$edge_ip" "$wazuh_ip" "$origins" "$vite_hosts"
  overlay=$edge_overlay
fi

# Image Mac diimpor ke containerd K3s; arsip sementara dihapus setelah selesai.
make k8s-images
docker save yukiii-ujian:local kevinside-backend:local kevinside-frontend:local -o "$tmp_images"
# Import ke setiap node karena containerd pada tiap VM memiliki image store sendiri.
for node in $node_names; do
  multipass transfer "$tmp_images" "$node:/tmp/kevinside-images.tar"
  multipass exec "$node" -- sudo k3s ctr images import /tmp/kevinside-images.tar
  multipass exec "$node" -- rm -f /tmp/kevinside-images.tar
done

# Target ini menunggu PostgreSQL dan migrasi sebelum menerapkan aplikasi.
make k8s-apply KUBE_CONTEXT="$context" K8S_OVERLAY="$overlay"
# Tag local tetap sama; restart memastikan Pod menggunakan image yang baru diimpor.
kubectl --context "$context" -n kevinside rollout restart deployment/backend deployment/frontend deployment/ujian
kubectl --context "$context" -n kevinside rollout status deployment/ujian --timeout=240s
kubectl --context "$context" -n kevinside rollout status deployment/backend --timeout=240s
kubectl --context "$context" -n kevinside rollout status deployment/frontend --timeout=240s
kubectl --context "$context" -n kevinside get pods,svc,pvc
if [ "${EDGE_VM:-0}" = 1 ]; then
  TRAEFIK_DIR=$(cd "$traefik_dir" && pwd)
  export TRAEFIK_DIR
  make -C "$terraform_dir" edge-configure VM_NAME="$vm_name" WORKER_NAME="${K8S_WORKER_NAME:-kevinside-k3s-worker}"
fi
printf '\nAkses frontend: KUBECONFIG="%s" make k8s-forward KUBE_CONTEXT="%s"\n' "$config_path" "$context"

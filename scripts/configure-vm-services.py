#!/usr/bin/env python3
"""Menyiapkan konfigurasi privat untuk VM Multipass tanpa menampilkan credential."""
import json
import os
from pathlib import Path
import shlex
import subprocess


def vm_ip(name):
    data = json.loads(subprocess.check_output(['multipass', 'info', name, '--format', 'json']))
    ips = data['info'][name]['ipv4']
    if not ips:
        raise SystemExit(f'VM {name} tidak memiliki alamat; jalankan VM terlebih dahulu.')
    return ips[0]


def replace_values(text, values):
    # Pertahankan konfigurasi lain, termasuk password PostgreSQL dan JWT.
    lines = [line for line in text.splitlines() if line.split('=', 1)[0] not in values]
    lines.extend(f'{key}={value}' for key, value in values.items())
    return '\n'.join(lines) + '\n'


def private_write(path, text):
    # Credential tidak dicetak dan file hanya dapat dibaca pemilik.
    fd = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
    with os.fdopen(fd, 'w') as output:
        output.write(text)
    os.chmod(path, 0o600)


minio = vm_ip(os.getenv('MINIO_VM_NAME', 'yukiii-minio'))
wazuh = vm_ip(os.getenv('WAZUH_VM_NAME', 'yukiii-wazuh'))
raw = subprocess.check_output(['multipass', 'exec', os.getenv('MINIO_VM_NAME', 'yukiii-minio'), '--', 'sudo', 'docker', 'inspect', '--format', '{{json .Config.Env}}', 'yukiii-minio-minio-1'])
env = dict(item.split('=', 1) for item in json.loads(raw) if '=' in item)
user, password = env.get('MINIO_ROOT_USER', ''), env.get('MINIO_ROOT_PASSWORD', '')
if not user or not password or any('\n' in x or '\r' in x for x in (user, password)):
    raise SystemExit('Credential MinIO tidak tersedia atau tidak didukung.')
secret = Path('kubernetes/secret.local.env')
if not secret.exists():
    raise SystemExit('Secret Kubernetes tidak ditemukan. Jalankan k8s lokal dahulu atau pulihkan secret lama.')
private_write(str(secret), replace_values(secret.read_text(), {'MINIO_ACCESS_KEY': user, 'MINIO_SECRET_KEY': password}))
values = {'MINIO_ENDPOINT': minio + ':9000', 'MINIO_DOCKER_ENDPOINT': minio + ':9000', 'MINIO_PUBLIC_ENDPOINT': minio + ':9000', 'MINIO_REGION': 'us-east-1', 'MINIO_ACCESS_KEY': user, 'MINIO_SECRET_KEY': password, 'MINIO_BUCKET': 'kevinside', 'MINIO_USE_SSL': 'false', 'WAZUH_SYSLOG_ENABLED': 'true', 'WAZUH_SYSLOG_ADDRESS': wazuh + ':514', 'WAZUH_HEALTHCHECK_ADDRESS': wazuh + ':55000', 'WAZUH_LOCAL_HEALTHCHECK_ADDRESS': wazuh + ':55000'}
# Shell dan Docker Compose membaca file ini; kutip nilai agar karakter khusus aman.
base = Path('.env').read_text() if Path('.env').exists() else ''
private_write('.env.vm', replace_values(base, {key: shlex.quote(value) for key, value in values.items()}))
base_config = Path('kubernetes/overlays/local/config.env').read_text()
config = {key: value for key, value in values.items() if key in ('MINIO_ENDPOINT', 'MINIO_PUBLIC_ENDPOINT', 'MINIO_REGION', 'MINIO_BUCKET', 'MINIO_USE_SSL', 'WAZUH_SYSLOG_ENABLED', 'WAZUH_SYSLOG_ADDRESS', 'WAZUH_HEALTHCHECK_ADDRESS')}
private_write('kubernetes/config.vm.env', replace_values(base_config, config))
print('Konfigurasi privat VM disiapkan; credential tidak ditampilkan.')

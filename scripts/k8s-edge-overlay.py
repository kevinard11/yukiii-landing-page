#!/usr/bin/env python3
"""Buat overlay lokal tanpa menyimpan IP dan sertifikat di Git."""
import ipaddress
import json
from pathlib import Path
import shutil
import sys


def main():
    overlay, ca, audit_token, edge_ip, wazuh_ip, origins, vite_hosts = sys.argv[1:]
    root = Path(overlay)
    edge_ip = str(ipaddress.IPv4Address(edge_ip))
    wazuh_ip = str(ipaddress.IPv4Address(wazuh_ip))
    shutil.copyfile(ca, root / "ca.crt")
    shutil.copyfile(audit_token, root / "audit-proxy.token")
    # Domain yang sama menjaga SNI dan tanda tangan S3 antara browser dan Pod.
    settings = {
        "AUTH_COOKIE_SECURE": "true",
        "AUTH_LOCAL_HTTP_ORIGINS": "http://localhost:5174,http://127.0.0.1:5174",
        "AUTH_ALLOWED_ORIGINS": origins,
        "PASSWORD_RESET_URL": "https://yukiii-kevinside.com/reset-password",
        "MINIO_ENDPOINT": "yukiii-minio.com:443",
        "MINIO_PUBLIC_ENDPOINT": "yukiii-minio.com:443",
        "MINIO_USE_SSL": "true",
        "WAZUH_SYSLOG_ENABLED": "true",
        "WAZUH_SYSLOG_ADDRESS": f"{wazuh_ip}:514",
        "WAZUH_HEALTHCHECK_URL": "https://yukiii-wazuh.com/",
        # Hubungi IP gateway dari Pod sambil memverifikasi nama DNS pada sertifikat.
        "TRAEFIK_HEALTHCHECK_URL": origins.split(",", 1)[0] + "/.well-known/kevinside/traefik",
        "TRAEFIK_HEALTHCHECK_DIAL_ADDRESS": f"{edge_ip}:443",
        "TRAEFIK_HEALTHCHECK_CA_FILE": "/edge-ca/ca.crt",
        "EDGE_TLS_CA_FILE": "/edge-ca/ca.crt",
        "AUDIT_PROXY_TOKEN_FILE": "/edge-audit/token",
    }
    patch = {
        "apiVersion": "apps/v1", "kind": "Deployment", "metadata": {"name": "backend"},
        "spec": {"template": {"spec": {
            "hostAliases": [{"ip": edge_ip, "hostnames": ["yukiii-minio.com", "yukiii-wazuh.com", "yukiii-kevinside.com"]}],
            "volumes": [
                {"name": "edge-ca", "configMap": {"name": "kevinside-edge-ca"}},
                {"name": "edge-audit", "secret": {"secretName": "kevinside-edge-audit", "defaultMode": 0o440}},
            ],
            "containers": [{
                "name": "backend",
                "volumeMounts": [
                    {"name": "edge-ca", "mountPath": "/edge-ca", "readOnly": True},
                    {"name": "edge-audit", "mountPath": "/edge-audit", "readOnly": True},
                ],
            }],
        }}},
    }
    frontend_patch = {
        "apiVersion": "apps/v1", "kind": "Deployment", "metadata": {"name": "frontend"},
        "spec": {"template": {"spec": {"containers": [
            {"name": "frontend", "env": [{"name": "EDGE_VITE_HOSTS", "value": vite_hosts}]}
        ]}}},
    }
    manifest = {
        "apiVersion": "kustomize.config.k8s.io/v1beta1",
        "kind": "Kustomization",
        "resources": ["../local-two-node"],
        "namespace": "kevinside",
        "configMapGenerator": [
            {"name": "kevinside-config", "behavior": "merge", "literals": [
                f"{key}={value}" for key, value in settings.items()
            ]},
            {"name": "kevinside-edge-ca", "files": ["ca.crt"]},
        ],
        "secretGenerator": [{"name": "kevinside-edge-audit", "files": ["token=audit-proxy.token"]}],
        "patches": [{"patch": json.dumps(patch)}, {"patch": json.dumps(frontend_patch)}],
    }
    (root / "kustomization.yaml").write_text(json.dumps(manifest, indent=2) + "\n")


if __name__ == "__main__":
    main()

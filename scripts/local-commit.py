"""Pilih perubahan source KevInside tanpa menyertakan konfigurasi lokal."""
import os
import subprocess
import sys
from pathlib import Path


def git(*args):
    return subprocess.check_output(["git", "--literal-pathspecs", *args])


def source(path):
    p = Path(path)
    name = p.name.lower()
    if name.startswith((".env", "secret.", "secrets.", "credentials.", "docker-compose.ghcr.")) or p.suffix.lower() in {
        ".key", ".pem", ".pfx", ".jks", ".p12", ".env", ".log", ".crt", ".token", ".local"
    } or "kubeconfig" in name or ".local." in name:
        return False
    if path in tracked or path == "backend/internal/documents/undangan.docx":
        return True
    # File baru harus berada di folder source dan memakai tipe yang dikenali.
    return path.startswith(("backend/", "frontend/", "database/", "scripts/", "kubernetes/", ".github/workflows/")) and (
        p.name == "Dockerfile" or p.suffix in {
            ".go", ".vue", ".js", ".ts", ".css", ".html", ".sql", ".sh", ".py",
            ".md", ".svg", ".yaml", ".yml", ".mod", ".sum"
        }
    )


def paths(*args):
    return set(os.fsdecode(git("ls-files", "-z", *args)).split("\0")) - {""}


if git("diff", "--cached", "--name-only"):
    sys.exit("Ada perubahan staged. Selesaikan commit tersebut dahulu agar tidak tercampur.")
tracked = paths("--modified")
changes = tracked | paths("--others", "--exclude-standard")
selected = sorted(filter(source, changes))
for path in sorted(changes):
    print("Sertakan" if path in selected else "Lewati  ", path)
if not selected:
    print("Tidak ada perubahan source untuk di-commit.")
    sys.exit(0)
git("diff", "--check", "--", *selected)
if sys.argv[1] == "commit":
    message = os.environ.get("MESSAGE", "").strip() or "Perbarui source KevInside"
    git("add", "--", *selected)
    subprocess.run(["git", "commit", "-m", message], check=True)

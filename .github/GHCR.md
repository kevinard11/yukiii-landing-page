# Publikasi image KevInside

Workflow publish-ghcr.yml berjalan ketika pull request ke main-prod selesai
di-merge. Image dibuat dari merge commit dengan target Docker k3s, untuk
linux/amd64 dan linux/arm64.

Untuk repository kevinard11/yukiii-landing-page, nama image adalah:

- ghcr.io/kevinard11/yukiii-landing-page/backend:sha-<merge-commit-sha>
- ghcr.io/kevinard11/yukiii-landing-page/frontend:sha-<merge-commit-sha>

Tag memakai SHA lengkap agar deployment memilih versi yang jelas. Lihat tab
Actions untuk tag hasil build. Backend dan frontend memiliki job publikasi
masing-masing. Sebelum deployment, pastikan kedua job selesai dengan sukses.

Autentikasi memakai GITHUB_TOKEN dengan izin packages:write di job publikasi.
GitHub Packages harus mengizinkan repository menulis paket tersebut. Untuk
paket privat, mesin deployment membutuhkan kredensial yang dapat membaca paket.

Gabungkan perubahan workflow ini ke main dan sertakan file workflow pada PR
yang dipromosikan ke main-prod. Branch main-prod lokal sudah dibuat dari main.
Push branch dan promosi PR dilakukan setelah perubahan siap diterbitkan.

Workflow menghasilkan image. Pemilihan tag dan rollout environment tetap
dilakukan melalui alur deployment yang dipakai operator.

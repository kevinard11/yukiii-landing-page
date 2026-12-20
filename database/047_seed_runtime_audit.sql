-- Simpan riwayat audit sebagai Page admin tanpa menimpa dokumen yang sudah dapat diedit.
INSERT INTO public.pages (user_id, title, content)
SELECT u.user_id, 'KevInside · Audit runtime dan patch Trivy Desember 2026',
$page$
{
  "version": 1,
  "blocks": [
    {"type":"heading","data":{"level":2,"text":"Optimasi runtime dan tindak lanjut SIEM"}},
    {"type":"paragraph","data":{"text":"Penghematan UAT berasal dari pengurangan pekerjaan startup database. Usulan memakai binary backend siap pakai dengan container root tidak diterapkan. Perbandingan mencakup ukuran artefak dan pekerjaan startup. CPU dan RAM saat layanan berjalan belum diukur."}},
    {"type":"paragraph","data":{"text":"Dashboard Wazuh sebelumnya sudah merespons, tetapi pengiriman syslog lab terhambat karena backend tidak bisa menulis ke direktori antrean. Checkout uji KevInside memakai direktori antrean K3s yang bisa ditulis oleh proses non-root. Pengiriman diuji lagi sampai dokumen terlihat di Indexer."}},
    {"type":"heading","data":{"level":2,"text":"Hasil pemindaian High dan Critical"}},
    {"type":"table","data":{"rows":[
      ["Layanan","Sebelum → sesudah","Perubahan atau temuan tersisa"],
      ["Traefik","46 → 0","Traefik 3.8.2 dengan toolchain Go dan paket jaringan yang dipatch. Terraform Multipass dan Codespaces memakai build ini."],
      ["Nginx","99 → 0","Nginx 1.30.9 dengan paket Alpine yang diperbarui. Rute rollback diuji melalui HTTPS."],
      ["Minesweeper","63 → 0","Python, Alpine, dan dependensi ASGI diperbarui. DEV memerlukan Python 3.11+ dan menyimpan venv per versi."],
      ["MinIO","91 → 6","Perbaikan toolchain dan modul Go serta paket Alpine. Trivy mencatat 2 Critical dan 4 High di kode inti tanpa versi perbaikan. Branch disimpan lokal."],
      ["Wazuh","0 di paket OS ketiga image","Temuan bawaan tersisa pada Manager 133, Indexer 56, dan Dashboard 60. Build dan uji memakai seri 4.14."]
    ]}},
    {"type":"heading","data":{"level":2,"text":"Verifikasi lingkungan"}},
    {"type":"bullet_list","data":{"items":[
      "DEV dan UAT lulus untuk HTTPS, sesi, login, serta permainan Minesweeper tamu dan akun.",
      "Prod lab lulus dengan dua node K3s Ready, migrasi selesai, dua replika frontend dan backend siap, HTTPS melalui gateway, dan Minesweeper pulih setelah layanan dijalankan kembali.",
      "Wazuh mengindeks arsip 100500 dan alert 100503 dari DEV, UAT, dan Prod lab. Uji bucket S3 pada image MinIO final juga lulus.",
      "Replika Codespaces lokal lulus untuk login, permainan tamu dan akun, serta pemulihan setelah restart. Bukti ini berasal dari replika lokal."
    ]}}
  ]
}
$page$::jsonb
FROM public."user" u
JOIN public."role" r ON r.role_id = u.role_id
WHERE u.username = 'admin' AND r.role_name = 'admin'
  AND NOT u.is_deleted AND NOT r.is_deleted
  AND NOT EXISTS (
    SELECT 1 FROM public.pages p
    WHERE p.user_id = u.user_id
      AND p.title = 'KevInside · Audit runtime dan patch Trivy Desember 2026'
  );

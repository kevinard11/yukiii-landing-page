-- Halaman panduan milik admin dibuat sekali tanpa menimpa isi yang telah diedit.
DO $check_admin$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM public."user" WHERE username = 'admin') THEN
        RAISE EXCEPTION 'User admin tidak ditemukan; panduan Kubernetes belum dapat dibuat';
    END IF;
END
$check_admin$;

INSERT INTO public.pages (user_id, title, content)
SELECT admin.user_id, 'Memahami Control Plane dan Worker Kubernetes',
$content${"version":1,"blocks":[
{"type":"heading","data":{"level":2,"text":"Peran di dalam cluster"}},
{"type":"paragraph","data":{"text":"Control plane mengatur kondisi cluster: API server menerima perintah, scheduler memilih node untuk Pod, dan controller berusaha menjaga kondisi yang diminta. Worker menjalankan Pod aplikasi melalui agent dan container runtime. Keduanya bekerja dalam satu cluster."}},
{"type":"paragraph","data":{"text":"Pada KevInside, VM kevinside-k3s menjalankan control plane K3s sekaligus dapat menjalankan Pod. VM kevinside-k3s-worker menjalankan K3s agent dan Pod. Frontend dan backend masing-masing memiliki dua replika yang diutamakan tersebar ke kedua node; penempatannya bergantung pada kondisi dan kapasitas node."}},
{"type":"heading","data":{"level":2,"text":"Mengapa control plane menjalankan Pod?"}},
{"type":"paragraph","data":{"text":"Node control plane pada konfigurasi ini juga dapat menerima workload. Preferensi anti-affinity mendorong penyebaran replika frontend dan backend, bukan mewajibkan semua aplikasi hanya di worker. PostgreSQL berada pada server karena volume lokalnya terikat pada node itu."}},
{"type":"heading","data":{"level":2,"text":"Alur akses aplikasi"}},
{"type":"paragraph","data":{"text":"Browser → port-forward lokal → Service frontend → Pod frontend → Service backend → Pod backend → PostgreSQL bila diperlukan. Service dapat memilih Pod yang siap pada server atau worker. Control plane mengelola cluster; request aplikasi tidak harus melalui API server Kubernetes."}},
{"type":"heading","data":{"level":2,"text":"Memeriksa node dan Pod"}},
{"type":"ordered_list","data":{"items":["Di Mac, dari repository yukiii-terraform, jalankan make kubeconfig jika kubeconfig belum tersedia.","Jalankan kubectl --kubeconfig \"$HOME/.kube/kevinside-k3s.yaml\" get nodes -o wide untuk melihat status node.","Jalankan kubectl --kubeconfig \"$HOME/.kube/kevinside-k3s.yaml\" get pods -n kevinside -o wide dan lihat kolom NODE.","Untuk memfilter worker, tambahkan --field-selector spec.nodeName=kevinside-k3s-worker.","Di VM worker, sudo systemctl status k3s-agent --no-pager memeriksa agent. sudo k3s crictl pods dan sudo k3s crictl ps menampilkan sandbox dan container lokal pada worker."]}},
{"type":"paragraph","data":{"text":"kubectl memerlukan kubeconfig yang menunjuk ke Kubernetes API server. Jika konfigurasi tidak ditemukan, kubectl dapat mencoba localhost:8080 dan gagal. Kubeconfig admin bersifat rahasia dan tidak boleh dimasukkan ke Git."}},
{"type":"heading","data":{"level":2,"text":"Jika salah satu VM mati"}},
{"type":"paragraph","data":{"text":"Jika worker mati, Kubernetes dapat mencoba menjadwalkan ulang Pod pada node server jika kapasitas tersedia. Jika server mati, control plane dan PostgreSQL yang tersimpan pada volume lokal server terdampak. Dua VM ini belum menyediakan high availability penuh; backup dan pemulihan data tetap dibutuhkan."}},
{"type":"paragraph","data":{"text":"Untuk lingkungan produksi, jumlah control plane dan worker perlu disesuaikan dengan kebutuhan dan biaya. K3s dengan embedded etcd umumnya menggunakan tiga server untuk quorum, ditambah worker sesuai kapasitas. Database, storage, jaringan dan akses masuk juga perlu dirancang agar tersedia saat terjadi kegagalan."}}
]}$content$::jsonb
FROM public."user" AS admin
WHERE admin.username = 'admin'
  AND NOT EXISTS (
      SELECT 1 FROM public.pages AS existing
      WHERE existing.user_id = admin.user_id
        AND existing.title = 'Memahami Control Plane dan Worker Kubernetes'
  );

<script setup>
import { can } from "../stores/permissions.js";
// onMounted memuat album user dan detail foto saat halaman Album dibuka.
import { computed, onMounted, reactive, ref } from "vue";
import { useRouter } from "vue-router";
import { authSession, clearAuthSession } from "../stores/authSession.js";
import { createAlbum, deleteAlbum, deleteAlbumPhoto, getAlbum, getAlbumPhoto, listAlbums, updateAlbum, uploadAlbumPhoto } from "../services/albumService.js";

const router = useRouter();
const albums = ref([]);
const selectedAlbumID = ref(null);
const selectedAlbum = ref(null);
const photoURLs = ref({});
const loadedPhotoIDs = ref({});
const failedPhotoIDs = ref({});
const loadingAlbums = ref(true);
const loadingDetail = ref(false);
const savingAlbum = ref(false);
const uploadingPhoto = ref(false);
const deletingPhotoID = ref(null);
const deletingAlbum = ref(false);
const searchText = ref("");
const errorMessage = ref("");
const successMessage = ref("");
const editorOpen = ref(false);
const albumLibraryCollapsed = ref(false);
const editingAlbumID = ref(null);
const detailRequestVersion = ref(0);
const uploadForm = reactive({ file: null, notes: "" });
const form = reactive({ title: "", description: "" });

// Filter album berdasarkan judul, deskripsi, atau ID supaya daftar panjang mudah dicari.
const filteredAlbums = computed(() => {
  const query = searchText.value.trim().toLocaleLowerCase("id-ID");
  if (!query) return albums.value;
  return albums.value.filter((album) => `${album.album_id} ${album.title} ${album.description}`.toLocaleLowerCase("id-ID").includes(query));
});

// handleRequestError menampilkan pesan backend dan mengakhiri sesi bila token tidak berlaku.
async function handleRequestError(error) {
  errorMessage.value = error.message || "Permintaan Album gagal.";
  if (error.status === 401) {
    clearAuthSession();
    await router.replace({ name: "login" });
  }
}

// loadAlbums memuat daftar album dan mempertahankan pilihan selama album masih ada.
async function loadAlbums(preferredAlbumID = selectedAlbumID.value) {
  loadingAlbums.value = true;
  errorMessage.value = "";
  try {
    albums.value = await listAlbums();
    const nextID = albums.value.some((album) => album.album_id === preferredAlbumID) ? preferredAlbumID : albums.value[0]?.album_id || null;
    if (nextID) await selectAlbum(nextID);
    else { selectedAlbumID.value = null; selectedAlbum.value = null; photoURLs.value = {}; loadedPhotoIDs.value = {}; failedPhotoIDs.value = {}; }
  } catch (error) {
    await handleRequestError(error);
  } finally {
    loadingAlbums.value = false;
  }
}

// Gambar dapat gagal dimuat setelah URL presigned berhasil dibuat, misalnya saat MinIO mati.
function markPhotoPreviewUnavailable(photoID) {
  loadedPhotoIDs.value = { ...loadedPhotoIDs.value, [photoID]: false };
  failedPhotoIDs.value = { ...failedPhotoIDs.value, [photoID]: true };
}

// Tautan foto baru diaktifkan setelah browser berhasil memuat object dari storage.
function markPhotoPreviewLoaded(photoID) {
  loadedPhotoIDs.value = { ...loadedPhotoIDs.value, [photoID]: true };
}

// selectAlbum memuat detail dan URL sementara foto; nomor request mencegah respons lama menimpa pilihan baru.
async function selectAlbum(albumID) {
  const version = ++detailRequestVersion.value;
  selectedAlbumID.value = albumID;
  selectedAlbum.value = null;
  photoURLs.value = {};
  loadedPhotoIDs.value = {};
  failedPhotoIDs.value = {};
  loadingDetail.value = true;
  errorMessage.value = "";
  try {
    const detail = await getAlbum(albumID);
    if (version !== detailRequestVersion.value) return;
    selectedAlbum.value = detail;
    // URL presigned diminta untuk tiap foto secara paralel agar gambar dapat dipratinjau dari MinIO.
    const results = await Promise.allSettled((detail.photos || []).map(async (photo) => {
      const access = await getAlbumPhoto(albumID, photo.photo_id);
      return [photo.photo_id, access.access_url];
    }));
    if (version !== detailRequestVersion.value) return;
    const urls = {};
    for (const result of results) {
      if (result.status === "fulfilled") {
        const [photoID, accessURL] = result.value;
        urls[photoID] = accessURL;
      } else if (result.reason?.status === 401) {
        await handleRequestError(result.reason);
        return;
      }
    }
    photoURLs.value = urls;
  } catch (error) {
    if (version === detailRequestVersion.value) await handleRequestError(error);
  } finally {
    if (version === detailRequestVersion.value) loadingDetail.value = false;
  }
}

// openEditor menyiapkan form kosong untuk album baru atau mengisi data album untuk diedit.
function openEditor(album = null) {
  errorMessage.value = "";
  successMessage.value = "";
  editingAlbumID.value = album?.album_id || null;
  form.title = album?.title || "";
  form.description = album?.description || "";
  editorOpen.value = true;
}

// saveAlbum memakai POST saat membuat album dan PATCH saat mengeditnya.
async function saveAlbum() {
  if (!form.title.trim()) { errorMessage.value = "Judul album wajib diisi."; return; }
  savingAlbum.value = true;
  errorMessage.value = "";
  successMessage.value = "";
  try {
    const body = { title: form.title.trim(), description: form.description.trim() };
    const album = editingAlbumID.value ? await updateAlbum(editingAlbumID.value, body) : await createAlbum(body);
    editorOpen.value = false;
    successMessage.value = editingAlbumID.value ? "Album berhasil diperbarui." : "Album berhasil dibuat.";
    await loadAlbums(album.album_id);
  } catch (error) {
    await handleRequestError(error);
  } finally {
    savingAlbum.value = false;
  }
}

// removeAlbum meminta konfirmasi sebab backend menghapus semua foto beserta album.
async function removeAlbum() {
  if (!selectedAlbum.value || !window.confirm(`Hapus album “${selectedAlbum.value.title}” beserta semua fotonya?`)) return;
  deletingAlbum.value = true;
  errorMessage.value = "";
  successMessage.value = "";
  try {
    await deleteAlbum(selectedAlbum.value.album_id);
    successMessage.value = "Album dan foto-fotonya berhasil dihapus.";
    await loadAlbums(null);
  } catch (error) {
    await handleRequestError(error);
  } finally {
    deletingAlbum.value = false;
  }
}

// rememberUploadFile menyimpan file pilihan dan menolak file di atas batas 10 MiB dari API.
function rememberUploadFile(event) {
  uploadForm.file = event.target.files?.[0] || null;
  event.target.value = "";
  errorMessage.value = "";
  // Selaraskan format front-end dengan allowlist ekstensi yang divalidasi backend.
  const allowedExtensions = [".jpg", ".jpeg", ".png", ".gif", ".webp", ".svg"];
  const extension = uploadForm.file?.name.toLowerCase().match(/\.[^.]+$/)?.[0];
  if (uploadForm.file && !allowedExtensions.includes(extension)) {
    errorMessage.value = "Format foto harus JPG, PNG, GIF, WebP, atau SVG.";
    uploadForm.file = null;
    return;
  }
  if (uploadForm.file && uploadForm.file.size > 10 * 1024 * 1024) {
    errorMessage.value = "Ukuran foto maksimal 10 MiB.";
    uploadForm.file = null;
    return;
  }
  // Backend membatasi SVG statis hingga 1 MiB untuk mengurangi risiko file berbahaya.
  if (uploadForm.file && extension === ".svg" && uploadForm.file.size > 1024 * 1024) {
    errorMessage.value = "Ukuran file SVG maksimal 1 MiB.";
    uploadForm.file = null;
  }
}

// uploadPhoto mengirim file dan catatan melalui multipart, lalu memuat kembali foto album.
async function uploadPhoto() {
  if (!selectedAlbum.value || !uploadForm.file) { errorMessage.value = "Pilih file foto terlebih dahulu."; return; }
  uploadingPhoto.value = true;
  errorMessage.value = "";
  successMessage.value = "";
  try {
    const albumID = selectedAlbum.value.album_id;
    await uploadAlbumPhoto(albumID, uploadForm.file, uploadForm.notes.trim());
    uploadForm.file = null;
    uploadForm.notes = "";
    successMessage.value = "Foto berhasil ditambahkan ke album.";
    await selectAlbum(albumID);
  } catch (error) {
    await handleRequestError(error);
  } finally {
    uploadingPhoto.value = false;
  }
}

// removePhoto menghapus foto setelah konfirmasi dan memperbarui detail album.
async function removePhoto(photo) {
  if (!window.confirm(`Hapus foto “${photo.original_filename}”?`)) return;
  deletingPhotoID.value = photo.photo_id;
  errorMessage.value = "";
  successMessage.value = "";
  try {
    const albumID = selectedAlbum.value.album_id;
    await deleteAlbumPhoto(albumID, photo.photo_id);
    successMessage.value = "Foto berhasil dihapus.";
    await selectAlbum(albumID);
  } catch (error) {
    await handleRequestError(error);
  } finally {
    deletingPhotoID.value = null;
  }
}

// formatDate menampilkan waktu album atau foto memakai bahasa dan zona waktu browser.
function formatDate(value) {
  if (!value) return "";
  return new Intl.DateTimeFormat("id-ID", { dateStyle: "medium", timeStyle: "short" }).format(new Date(value));
}

// formatBytes mengubah ukuran foto dari byte menjadi KB atau MB yang mudah dibaca.
function formatBytes(value) {
  if (value < 1024 * 1024) return `${(value / 1024).toFixed(0)} KB`;
  return `${(value / (1024 * 1024)).toFixed(1)} MB`;
}

onMounted(() => loadAlbums());
</script>

<template>
  <main class="album-workspace" :class="{ 'album-library-is-collapsed': albumLibraryCollapsed }">
    <aside class="album-library" :class="{ 'album-library-collapsed': albumLibraryCollapsed }" aria-label="Daftar album">
      <header class="album-library-header"><div><p class="album-eyebrow">KEVINSIDE WORKSPACE</p><h1>Album</h1></div><button class="album-collapse-button" type="button" :aria-expanded="!albumLibraryCollapsed" :aria-label="albumLibraryCollapsed ? 'Perluas daftar album' : 'Ringkas daftar album'" :title="albumLibraryCollapsed ? 'Perluas daftar album' : 'Ringkas daftar album'" @click="albumLibraryCollapsed = !albumLibraryCollapsed">{{ albumLibraryCollapsed ? '›' : '‹' }}</button><button v-if="can('albums', 'create')" class="album-create-button" type="button" aria-label="Buat album baru" title="Buat album baru" @click="openEditor()">＋</button></header>
      <label class="album-search"><span aria-hidden="true">⌕</span><input v-model="searchText" type="search" placeholder="Cari album" aria-label="Cari album" /></label>
      <div class="album-library-title"><span>ALBUM SAYA</span><span>{{ filteredAlbums.length }}</span></div>
      <p v-if="loadingAlbums && albums.length === 0" class="album-library-state">Memuat album…</p>
      <div v-else-if="filteredAlbums.length === 0" class="album-library-state">Belum ada album yang cocok.<button v-if="can('albums', 'create')" type="button" @click="openEditor()">＋ Buat album</button></div>
      <nav v-else class="album-library-list">
        <button v-for="album in filteredAlbums" :key="album.album_id" type="button" class="album-library-item" :class="{ 'is-selected': selectedAlbumID === album.album_id }" :title="albumLibraryCollapsed ? `${album.title} (#${album.album_id})` : undefined" @click="selectAlbum(album.album_id)"><span class="album-library-icon" aria-hidden="true">▧</span><span class="album-library-id">#{{ album.album_id }}</span><span class="album-library-copy"><strong>{{ album.title }}</strong><small>#{{ album.album_id }} · {{ formatDate(album.updated_at) }}</small></span></button>
      </nav>
      <footer class="album-library-footer">Foto disimpan di object storage</footer>
    </aside>

    <section class="album-main-panel">
      <p v-if="errorMessage" class="album-alert album-alert-error" role="alert">{{ errorMessage }}</p>
      <p v-if="successMessage" class="album-alert album-alert-success" role="status">{{ successMessage }}</p>
      <div v-if="loadingDetail" class="album-detail-state" role="status">Memuat album…</div>
      <div v-else-if="!selectedAlbum" class="album-detail-state album-welcome-state"><div class="album-welcome-icon" aria-hidden="true">▧</div><p class="album-eyebrow">YOUR PHOTO COLLECTION</p><h2>Simpan momen dalam koleksi yang tertata.</h2><p>Buat album, unggah foto, dan tambahkan catatan untuk setiap gambar.</p><button v-if="can('albums', 'create')" class="album-primary-button" type="button" @click="openEditor()">＋ Buat album</button></div>

      <article v-else class="album-detail">
        <header class="album-detail-header"><div class="album-detail-title"><p class="album-eyebrow">ALBUM · {{ selectedAlbum.album_id }}</p><h2>{{ selectedAlbum.title }}</h2><p>{{ selectedAlbum.description || "Belum ada deskripsi." }}</p><small>Diperbarui {{ formatDate(selectedAlbum.updated_at) }} · Path MinIO {{ selectedAlbum.object_prefix }}</small></div><div class="album-detail-actions"><button v-if="can('albums', 'edit')" class="album-secondary-button" type="button" @click="openEditor(selectedAlbum)">Edit album</button><button v-if="can('albums', 'delete')" class="album-delete-button" type="button" :disabled="deletingAlbum" @click="removeAlbum">{{ deletingAlbum ? "Menghapus…" : "Hapus album" }}</button></div></header>

        <section v-if="can('albums', 'create')" class="album-upload-panel" aria-labelledby="album-upload-title">
          <div class="album-section-heading"><div><p class="album-eyebrow">TAMBAHKAN FOTO</p><h3 id="album-upload-title">Unggah ke album ini</h3></div><span>Maksimal 10 MiB per foto</span></div>
          <div class="album-upload-fields"><label class="album-upload-file"><input type="file" accept=".jpg,.jpeg,.png,.gif,.webp,.svg,image/jpeg,image/png,image/gif,image/webp,image/svg+xml" :disabled="uploadingPhoto" @change="rememberUploadFile" /><span>{{ uploadForm.file ? uploadForm.file.name : "＋ Pilih foto" }}</span></label><label class="album-notes-field"><span>Catatan foto <small>(opsional)</small></span><input v-model="uploadForm.notes" maxlength="2000" placeholder="Contoh: Liburan keluarga di Bali" /></label><button class="album-primary-button" type="button" :disabled="uploadingPhoto || !uploadForm.file" @click="uploadPhoto">{{ uploadingPhoto ? "Mengunggah…" : "Unggah foto" }}</button></div>
          <p class="album-upload-hint">Format: JPG, PNG, GIF, WebP, atau SVG statis yang aman.</p>
        </section>

        <section class="album-photo-section" aria-labelledby="album-photos-title"><header class="album-section-heading"><div><p class="album-eyebrow">KOLEKSI</p><h3 id="album-photos-title">Foto <span>{{ selectedAlbum.photos?.length || 0 }}</span></h3></div></header>
          <div v-if="!selectedAlbum.photos?.length" class="album-empty-photos"><span aria-hidden="true">▧</span><p>Album ini belum memiliki foto.</p><small>Pilih foto di atas untuk mulai mengisi koleksi.</small></div>
          <div v-else class="album-photo-grid"><article v-for="photo in selectedAlbum.photos" :key="photo.photo_id" class="album-photo-card"><a v-if="photoURLs[photo.photo_id] && !failedPhotoIDs[photo.photo_id]" class="album-photo-preview" :class="{ 'album-photo-preview-loading': !loadedPhotoIDs[photo.photo_id] }" :href="loadedPhotoIDs[photo.photo_id] ? photoURLs[photo.photo_id] : undefined" :aria-disabled="!loadedPhotoIDs[photo.photo_id]" target="_blank" rel="noopener noreferrer" :aria-label="`Buka foto ${photo.original_filename}`" @click="!loadedPhotoIDs[photo.photo_id] && $event.preventDefault()"><span v-if="!loadedPhotoIDs[photo.photo_id]" class="album-photo-preview-status">Pratinjau tidak tersedia</span><img :src="photoURLs[photo.photo_id]" :alt="photo.notes || photo.original_filename" loading="lazy" @load="markPhotoPreviewLoaded(photo.photo_id)" @error="markPhotoPreviewUnavailable(photo.photo_id)" /></a><div v-else class="album-photo-preview album-photo-unavailable">Pratinjau tidak tersedia</div><div class="album-photo-card-body"><div class="album-photo-meta"><strong>{{ photo.original_filename }}</strong><small>{{ formatBytes(photo.size_bytes) }} · {{ photo.content_type }}</small></div><p v-if="photo.notes">{{ photo.notes }}</p><footer><span>{{ formatDate(photo.created_at) }}</span><button v-if="can('albums', 'delete')" class="album-photo-delete" type="button" :disabled="deletingPhotoID === photo.photo_id" @click="removePhoto(photo)">{{ deletingPhotoID === photo.photo_id ? "Menghapus…" : "Hapus" }}</button></footer></div></article></div>
        </section>
      </article>
    </section>

    <div v-if="editorOpen" class="album-editor-backdrop" @click.self="editorOpen = false" @keydown.esc="editorOpen = false"><section class="album-editor-dialog" role="dialog" aria-modal="true" :aria-labelledby="editingAlbumID ? 'album-edit-title' : 'album-create-title'">
      <header class="album-editor-header"><div><p class="album-eyebrow">KEVINSIDE ALBUM</p><h2 :id="editingAlbumID ? 'album-edit-title' : 'album-create-title'">{{ editingAlbumID ? "Edit album" : "Buat album" }}</h2></div><button class="album-close-button" type="button" aria-label="Tutup editor" @click="editorOpen = false">×</button></header>
      <form class="album-editor-form" @submit.prevent="saveAlbum"><label class="album-field"><span>Judul album <b>*</b></span><input v-model="form.title" maxlength="160" required autofocus placeholder="Contoh: Liburan Bali" /></label><label class="album-field"><span>Deskripsi</span><textarea v-model="form.description" maxlength="5000" rows="4" placeholder="Ceritakan isi album ini"></textarea></label><p v-if="errorMessage" class="album-alert album-alert-error" role="alert">{{ errorMessage }}</p><footer class="album-editor-actions"><button class="album-secondary-button" type="button" @click="editorOpen = false">Batal</button><button class="album-primary-button" type="submit" :disabled="savingAlbum">{{ savingAlbum ? "Menyimpan…" : editingAlbumID ? "Simpan perubahan" : "Buat album" }}</button></footer></form>
    </section></div>
  </main>
</template>

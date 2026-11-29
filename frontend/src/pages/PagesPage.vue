<script setup>
// onMounted memuat daftar dokumen dan task yang dapat ditautkan ke halaman.
import { computed, onMounted, reactive, ref } from "vue";
import { useRouter } from "vue-router";
import { authSession, clearAuthSession } from "../stores/authSession.js";
import { listTodos } from "../services/todoService.js";
import {
  createPage,
  deletePage,
  deletePageImage,
  getPage,
  getPageImage,
  listPages,
  updatePage,
  uploadPageImage,
} from "../services/pageService.js";

const router = useRouter();
const pages = ref([]);
const todoOptions = ref([]);
const selectedPageID = ref(null);
const selectedPage = ref(null);
const imageURLs = ref({});
const loadingPages = ref(true);
const loadingDetail = ref(false);
const saving = ref(false);
const uploadingImage = ref(false);
const deletingImageID = ref(null);
const searchText = ref("");
const errorMessage = ref("");
const successMessage = ref("");
const editorOpen = ref(false);
const libraryCollapsed = ref(false);
const todoRelationSearch = ref("");
const editingPageID = ref(null);
const imageAltText = ref("");
const detailRequestVersion = ref(0);
const nextBlockKey = ref(1);

// Form represents a versioned block document that the backend validates before saving.
const form = reactive({ title: "", todoIDs: [], blocks: [] });

const filteredPages = computed(() => {
  const query = searchText.value.trim().toLocaleLowerCase("id-ID");
  if (!query) return pages.value;
  return pages.value.filter((page) => `${page.title} ${pagePreview(page)}`.toLocaleLowerCase("id-ID").includes(query));
});
// Filter task relasi berdasarkan ID, judul, dan status supaya dropdown tetap mudah dipakai.
const filteredTodoOptions = computed(() => {
  const query = todoRelationSearch.value.trim().toLocaleLowerCase("id-ID");
  if (!query) return todoOptions.value;
  return todoOptions.value.filter((todo) =>
    `#${todo.todo_id} ${todo.title} ${todo.status}`.toLocaleLowerCase("id-ID").includes(query),
  );
});
// Label dropdown menunjukkan jumlah relasi terpilih tanpa menampilkan daftar yang panjang.
const todoSelectionLabel = computed(() => {
  const count = form.todoIDs.length;
  return count ? `${count} task dipilih` : "Pilih task yang terhubung";
});

const blockTypeOptions = [
  { value: "heading", label: "Judul bagian" },
  { value: "paragraph", label: "Paragraf" },
  { value: "bullet_list", label: "Daftar poin" },
  { value: "ordered_list", label: "Daftar bernomor" },
  { value: "quote", label: "Kutipan" },
  { value: "callout", label: "Catatan" },
  { value: "table", label: "Tabel" },
  { value: "divider", label: "Pemisah" },
];

// loadPages membaca seluruh halaman dan memilih dokumen yang diminta atau halaman pertama.
async function loadPages(preferredPageID = selectedPageID.value) {
  loadingPages.value = true;
  errorMessage.value = "";
  try {
    pages.value = await listPages(authSession.token);
    const nextPageID = pages.value.some((page) => page.page_id === preferredPageID)
      ? preferredPageID
      : pages.value[0]?.page_id || null;

    if (nextPageID) {
      await selectPage(nextPageID);
    } else {
      selectedPageID.value = null;
      selectedPage.value = null;
      imageURLs.value = {};
    }
  } catch (error) {
    await handleRequestError(error);
  } finally {
    loadingPages.value = false;
  }
}

// loadTodoOptions menyediakan task milik user untuk relasi opsional page-task.
async function loadTodoOptions() {
  try {
    todoOptions.value = await listTodos(authSession.token);
  } catch (error) {
    // Halaman tetap bisa digunakan saat daftar task belum tersedia.
    if (error.status === 401) await handleRequestError(error);
  }
}

// handleRequestError memusatkan pesan API dan logout bila JWT sesi sudah kedaluwarsa.
async function handleRequestError(error) {
  errorMessage.value = error.message || "Permintaan Pages gagal.";
  if (error.status === 401) {
    clearAuthSession();
    await router.replace({ name: "login" });
  }
}

// selectPage meminta detail halaman dan URL sementara gambar tanpa menghalangi konten teks.
async function selectPage(pageID) {
  const requestVersion = ++detailRequestVersion.value;
  selectedPageID.value = pageID;
  selectedPage.value = null;
  imageURLs.value = {};
  loadingDetail.value = true;
  errorMessage.value = "";

  try {
    const detail = await getPage(authSession.token, pageID);
    if (requestVersion !== detailRequestVersion.value) return;
    selectedPage.value = detail;

    // Setiap URL gambar dibuat terpisah dan memiliki masa berlaku dari backend.
    const imageResults = await Promise.allSettled(
      (detail.images || []).map(async (image) => {
        const access = await getPageImage(authSession.token, pageID, image.image_id);
        return [image.image_id, access.access_url];
      }),
    );
    if (requestVersion !== detailRequestVersion.value) return;

    const urls = {};
    for (const result of imageResults) {
      if (result.status === "fulfilled") {
        const [imageID, accessURL] = result.value;
        urls[imageID] = accessURL;
      } else if (result.reason?.status === 401) {
        await handleRequestError(result.reason);
        return;
      }
    }
    imageURLs.value = urls;
  } catch (error) {
    if (requestVersion === detailRequestVersion.value) await handleRequestError(error);
  } finally {
    if (requestVersion === detailRequestVersion.value) loadingDetail.value = false;
  }
}

// pagePreview mengambil potongan teks pertama untuk memudahkan pencarian dan pemilihan dokumen.
function pagePreview(page) {
  const firstTextBlock = (page.content?.blocks || []).find((block) => block.data?.text || block.data?.items?.length);
  if (!firstTextBlock) return "Halaman kosong";
  const text = firstTextBlock.data.text || firstTextBlock.data.items.join(" ");
  return text.length > 110 ? `${text.slice(0, 110)}…` : text;
}

// formatDate menampilkan waktu perubahan dengan locale browser pengguna.
function formatDate(value) {
  if (!value) return "";
  return new Intl.DateTimeFormat("id-ID", { dateStyle: "medium", timeStyle: "short" }).format(new Date(value));
}

// makeEditorBlock menormalisasi bentuk blok API ke field form yang mudah diedit.
function makeEditorBlock(block = { type: "paragraph", data: { text: "" } }) {
  const data = block.data || {};
  return {
    key: nextBlockKey.value++,
    type: block.type,
    text: data.text || "",
    level: data.level || 2,
    variant: data.variant || "info",
    itemsText: Array.isArray(data.items) ? data.items.join("\n") : "",
    rowsText: Array.isArray(data.rows) ? data.rows.map((row) => row.join(" | ")).join("\n") : "",
    imageID: data.image_id || null,
    altText: data.alt_text || "",
    pendingFile: null,
  };
}

// openEditor menyiapkan form kosong atau memetakan dokumen terpilih ke daftar blok editable.
function openEditor(page = null) {
  errorMessage.value = "";
  successMessage.value = "";
  editingPageID.value = page?.page_id || null;
  form.title = page?.title || "";
  form.todoIDs = (page?.linked_todos || []).map((todo) => todo.todo_id);
  form.blocks = (page?.content?.blocks || []).map((block) => makeEditorBlock(block));
  editorOpen.value = true;
}

// addBlock menambahkan tipe blok yang dipilih pengguna ke posisi akhir dokumen.
function addBlock(type) {
  const block = makeEditorBlock({ type, data: {} });
  if (type === "heading") block.level = 2;
  if (type === "callout") block.variant = "info";
  form.blocks.push(block);
}

// selectImageForBlock keeps the selected file in the editor until the page has an API ID.
function selectImageForBlock(block, event) {
  const file = event.target.files?.[0];
  event.target.value = "";
  if (!file) return;
  if (file.size > 1_000_000) {
    errorMessage.value = "Ukuran gambar maksimal 1 MB.";
    return;
  }
  if (!/^image\/(jpeg|png|gif|webp|svg\+xml)$/.test(file.type)) {
    errorMessage.value = "Pilih gambar JPG, PNG, GIF, WebP, atau SVG.";
    return;
  }
  errorMessage.value = "";
  block.pendingFile = file;
  block.imageID = null;
}

// changeBlockType mengganti isi blok agar data lama tidak salah dibaca sebagai tipe baru.
function changeBlockType(index, type) {
  const previousKey = form.blocks[index].key;
  form.blocks.splice(index, 1, { ...makeEditorBlock({ type, data: {} }), key: previousKey });
}

// moveBlock mengubah urutan blok tanpa mengubah payload blok lain.
function moveBlock(index, direction) {
  const targetIndex = index + direction;
  if (targetIndex < 0 || targetIndex >= form.blocks.length) return;
  const [block] = form.blocks.splice(index, 1);
  form.blocks.splice(targetIndex, 0, block);
}

// serializeBlocks mengubah input teks setiap editor block ke format JSON yang dipahami API.
function serializeBlocks() {
  return form.blocks.map((block) => {
    switch (block.type) {
      case "heading":
        return { type: "heading", data: { level: Number(block.level), text: block.text } };
      case "paragraph":
      case "quote":
        return { type: block.type, data: { text: block.text } };
      case "callout":
        return { type: "callout", data: { text: block.text, variant: block.variant } };
      case "bullet_list":
      case "ordered_list":
        return {
          type: block.type,
          data: { items: block.itemsText.split("\n").map((item) => item.trim()).filter(Boolean) },
        };
      case "table":
        return {
          type: "table",
          data: {
            rows: block.rowsText
              .split("\n")
              .filter((row) => row.trim())
              .map((row) => row.split("|").map((cell) => cell.trim())),
          },
        };
      case "image":
        // File baru diunggah setelah halaman tersimpan dan hanya ID-nya masuk ke JSON API.
        return block.pendingFile ? null : { type: "image", data: { image_id: Number(block.imageID), alt_text: block.altText } };
      case "divider":
        return { type: "divider", data: {} };
      default:
        return null;
    }
  }).filter((block) => block !== null);
}

// savePage memakai POST untuk dokumen baru dan PATCH untuk mengubah dokumen yang ada.
async function savePage() {
  if (!form.title.trim()) {
    errorMessage.value = "Judul halaman wajib diisi.";
    return;
  }
  if (form.blocks.some((block) => block.type === "image" && !block.imageID && !block.pendingFile)) {
    errorMessage.value = "Pilih file untuk setiap blok gambar baru.";
    return;
  }

  saving.value = true;
  errorMessage.value = "";
  successMessage.value = "";
  const imageBlocks = form.blocks.filter((block) => block.type === "image" && block.pendingFile);
  const body = {
    title: form.title.trim(),
    content: { version: 1, blocks: serializeBlocks() },
    todo_ids: form.todoIDs.map(Number),
  };

  try {
    let savedPage = editingPageID.value
      ? await updatePage(authSession.token, editingPageID.value, body)
      : await createPage(authSession.token, body);
    // Upload sesudah page punya ID; PATCH berikut menambahkan blok image ke dokumen final.
    for (const block of imageBlocks) {
      const uploaded = await uploadPageImage(authSession.token, savedPage.page_id, block.pendingFile, block.altText.trim());
      block.imageID = uploaded.image_id;
      block.pendingFile = null;
    }
    if (imageBlocks.length) {
      await updatePage(authSession.token, savedPage.page_id, {
        content: { version: 1, blocks: serializeBlocks() },
      });
    }
    editorOpen.value = false;
    successMessage.value = editingPageID.value ? "Halaman berhasil diperbarui." : "Halaman berhasil dibuat.";
    await loadPages(savedPage.page_id);
  } catch (error) {
    await handleRequestError(error);
  } finally {
    saving.value = false;
  }
}

// removeSelectedPage mengonfirmasi penghapusan sebelum API menghapus halaman dan seluruh gambarnya.
async function removeSelectedPage() {
  if (!selectedPage.value) return;
  if (!window.confirm(`Hapus halaman “${selectedPage.value.title}” beserta gambar yang tersimpan?`)) return;

  errorMessage.value = "";
  successMessage.value = "";
  try {
    await deletePage(authSession.token, selectedPage.value.page_id);
    successMessage.value = "Halaman berhasil dihapus.";
    selectedPageID.value = null;
    await loadPages(null);
  } catch (error) {
    await handleRequestError(error);
  }
}

// uploadImage membatasi ukuran file di browser lalu menambahkan blok image setelah upload berhasil.
async function uploadImage(event) {
  const file = event.target.files?.[0];
  event.target.value = "";
  if (!file || !selectedPage.value) return;
  if (file.size > 1_000_000) {
    errorMessage.value = "Ukuran gambar maksimal 1 MB.";
    return;
  }

  uploadingImage.value = true;
  errorMessage.value = "";
  successMessage.value = "";
  try {
    const pageID = selectedPage.value.page_id;
    const uploaded = await uploadPageImage(authSession.token, pageID, file, imageAltText.value.trim());
    const content = JSON.parse(JSON.stringify(selectedPage.value.content));
    content.blocks.push({
      type: "image",
      data: { image_id: uploaded.image_id, alt_text: uploaded.alt_text },
    });
    await updatePage(authSession.token, pageID, { content });
    imageAltText.value = "";
    successMessage.value = "Gambar berhasil diunggah.";
    await loadPages(pageID);
  } catch (error) {
    await handleRequestError(error);
  } finally {
    uploadingImage.value = false;
  }
}

// removeImage meminta API membersihkan object, metadata, dan blok gambarnya secara bersamaan.
async function removeImage(image) {
  if (!window.confirm(`Hapus gambar “${image.original_filename}” dari halaman ini?`)) return;
  deletingImageID.value = image.image_id;
  errorMessage.value = "";
  try {
    await deletePageImage(authSession.token, selectedPage.value.page_id, image.image_id);
    successMessage.value = "Gambar berhasil dihapus.";
    await loadPages(selectedPage.value.page_id);
  } catch (error) {
    await handleRequestError(error);
  } finally {
    deletingImageID.value = null;
  }
}

// onMounted memuat dokumen dan task referensi secara paralel.
onMounted(() => {
  loadPages();
  loadTodoOptions();
});
</script>

<template>
  <main class="pages-workspace" :class="{ 'pages-library-is-collapsed': libraryCollapsed }">
    <aside class="pages-library" :class="{ 'pages-library-collapsed': libraryCollapsed }" aria-label="Daftar halaman">
      <header class="pages-library-header">
        <div><p class="pages-eyebrow">KEVINSIDE WORKSPACE</p><h1>Pages</h1></div>
        <button class="pages-collapse-button" type="button" :aria-expanded="!libraryCollapsed" :aria-label="libraryCollapsed ? 'Perluas daftar halaman' : 'Ringkas daftar halaman'" :title="libraryCollapsed ? 'Perluas daftar halaman' : 'Ringkas daftar halaman'" @click="libraryCollapsed = !libraryCollapsed">{{ libraryCollapsed ? '›' : '‹' }}</button>
        <button class="pages-create-button" type="button" aria-label="Buat halaman baru" title="Buat halaman baru" @click="openEditor()">＋</button>
      </header>

      <label class="pages-search"><span aria-hidden="true">⌕</span><input v-model="searchText" type="search" placeholder="Cari halaman" aria-label="Cari halaman" /></label>
      <div class="pages-library-title"><span>HALAMAN SAYA</span><span>{{ filteredPages.length }}</span></div>

      <div v-if="loadingPages && pages.length === 0" class="pages-library-loading">Memuat halaman…</div>
      <div v-else-if="filteredPages.length === 0" class="pages-library-empty">Belum ada halaman.<button type="button" @click="openEditor()">Buat halaman pertama</button></div>
      <nav v-else class="pages-library-list">
        <button
          v-for="page in filteredPages"
          :key="page.page_id"
          type="button"
          class="pages-library-item"
          :class="{ 'is-selected': selectedPageID === page.page_id }"
          @click="selectPage(page.page_id)"
        >
          <span class="pages-library-item-icon" aria-hidden="true">▤</span>
          <span class="pages-library-id">#{{ page.page_id }}</span>
          <span class="pages-library-item-copy"><strong>{{ page.title }}</strong><small>{{ pagePreview(page) }}</small><small class="pages-library-item-date">{{ formatDate(page.updated_at) }}</small></span>
        </button>
      </nav>
      <footer class="pages-library-footer">Dokumen pribadi Anda</footer>
    </aside>

    <section class="pages-main-panel">
      <p v-if="errorMessage" class="pages-alert pages-alert-error" role="alert">{{ errorMessage }}</p>
      <p v-if="successMessage" class="pages-alert pages-alert-success" role="status">{{ successMessage }}</p>

      <div v-if="loadingDetail" class="pages-detail-state" role="status">Memuat halaman…</div>
      <div v-else-if="!selectedPage" class="pages-detail-state pages-welcome-state">
        <div class="pages-welcome-icon" aria-hidden="true">▤</div>
        <p class="pages-eyebrow">YOUR KNOWLEDGE SPACE</p>
        <h2>Catat ide dan susun pengetahuan Anda.</h2>
        <p>Buat halaman pertama untuk menyimpan catatan, daftar, tabel, dan gambar.</p>
        <button class="pages-primary-button" type="button" @click="openEditor()">＋ Buat halaman</button>
      </div>

      <article v-else class="page-document">
        <header class="page-document-header">
          <div class="page-document-title-wrap"><p class="pages-eyebrow">HALAMAN · {{ selectedPage.page_id }}</p><h2>{{ selectedPage.title }}</h2><p class="page-document-updated">Diperbarui {{ formatDate(selectedPage.updated_at) }}</p></div>
          <div class="page-document-actions">
            <button class="pages-secondary-button" type="button" @click="openEditor(selectedPage)">Edit</button>
            <button class="pages-delete-button" type="button" @click="removeSelectedPage">Hapus</button>
          </div>
        </header>

        <div v-if="selectedPage.linked_todos?.length" class="page-linked-todos">
          <span class="page-linked-label">TERHUBUNG KE TASK</span>
          <RouterLink v-for="todo in selectedPage.linked_todos" :key="todo.todo_id" :to="'/dashboard/todo'" class="page-linked-todo">✓ {{ todo.title }}</RouterLink>
        </div>

        <div class="page-document-content">
          <template v-for="(block, index) in selectedPage.content?.blocks || []" :key="`${block.type}-${index}`">
            <component v-if="block.type === 'heading'" :is="`h${block.data.level}`" class="page-content-heading">{{ block.data.text }}</component>
            <p v-else-if="block.type === 'paragraph'" class="page-content-paragraph">{{ block.data.text }}</p>
            <blockquote v-else-if="block.type === 'quote'" class="page-content-quote">{{ block.data.text }}</blockquote>
            <aside v-else-if="block.type === 'callout'" class="page-content-callout" :class="`callout-${block.data.variant || 'info'}`">{{ block.data.text }}</aside>
            <ul v-else-if="block.type === 'bullet_list'" class="page-content-list"><li v-for="(item, itemIndex) in block.data.items" :key="itemIndex">{{ item }}</li></ul>
            <ol v-else-if="block.type === 'ordered_list'" class="page-content-list"><li v-for="(item, itemIndex) in block.data.items" :key="itemIndex">{{ item }}</li></ol>
            <div v-else-if="block.type === 'table'" class="page-content-table-wrap"><table class="page-content-table"><tbody><tr v-for="(row, rowIndex) in block.data.rows" :key="rowIndex"><template v-for="(cell, cellIndex) in row" :key="cellIndex"><th v-if="rowIndex === 0">{{ cell }}</th><td v-else>{{ cell }}</td></template></tr></tbody></table></div>
            <hr v-else-if="block.type === 'divider'" class="page-content-divider" />
            <figure v-else-if="block.type === 'image'" class="page-content-image">
              <img v-if="imageURLs[block.data.image_id]" :src="imageURLs[block.data.image_id]" :alt="block.data.alt_text || ''" />
              <div v-else class="page-image-unavailable">Pratinjau gambar tidak tersedia.</div>
              <figcaption v-if="block.data.alt_text">{{ block.data.alt_text }}</figcaption>
            </figure>
          </template>
        </div>

        <section class="page-images-panel" aria-labelledby="page-images-title">
          <header><div><p class="pages-eyebrow">MEDIA</p><h3 id="page-images-title">Gambar halaman</h3></div></header>
          <div v-if="selectedPage.images?.length" class="page-image-list">
            <div v-for="image in selectedPage.images" :key="image.image_id" class="page-image-row">
              <img v-if="imageURLs[image.image_id]" :src="imageURLs[image.image_id]" :alt="image.alt_text || image.original_filename" />
              <div v-else class="page-image-thumb-placeholder">▧</div>
              <div class="page-image-copy"><strong>{{ image.original_filename }}</strong><small>{{ (image.size_bytes / 1000).toFixed(0) }} KB · {{ image.content_type }}</small></div>
              <button class="pages-delete-button" type="button" :disabled="deletingImageID === image.image_id" @click="removeImage(image)">{{ deletingImageID === image.image_id ? "Menghapus…" : "Hapus" }}</button>
            </div>
          </div>
          <form class="page-image-upload" @submit.prevent>
            <label class="page-image-alt"><span>Teks alternatif</span><input v-model="imageAltText" maxlength="500" placeholder="Jelaskan isi gambar" /></label>
            <label class="page-image-file"><input type="file" accept=".jpg,.jpeg,.png,.gif,.webp,.svg,image/jpeg,image/png,image/gif,image/webp,image/svg+xml" :disabled="uploadingImage" @change="uploadImage" /><span>{{ uploadingImage ? "Mengunggah…" : "＋ Unggah gambar" }}</span></label>
            <small>JPG, PNG, GIF, WebP, atau SVG. Maksimal 1 MB per gambar.</small>
          </form>
        </section>
      </article>
    </section>

    <div v-if="editorOpen" class="pages-editor-backdrop" @click.self="editorOpen = false" @keydown.esc="editorOpen = false">
      <section class="pages-editor-dialog" role="dialog" aria-modal="true" :aria-labelledby="editingPageID ? 'pages-editor-edit-title' : 'pages-editor-create-title'">
        <header class="pages-editor-header">
          <div><p class="pages-eyebrow">KEVINSIDE PAGES</p><h2 :id="editingPageID ? 'pages-editor-edit-title' : 'pages-editor-create-title'">{{ editingPageID ? "Edit halaman" : "Buat halaman" }}</h2></div>
          <button class="pages-close-button" type="button" aria-label="Tutup editor" @click="editorOpen = false">×</button>
        </header>

        <form class="pages-editor-form" @submit.prevent="savePage">
          <label class="pages-field pages-title-field"><span>Judul halaman <b>*</b></span><input v-model="form.title" maxlength="200" required autofocus placeholder="Contoh: Catatan Proyek" /></label>

          <div class="pages-editor-layout">
          <section class="pages-editor-main-column">
          <section class="pages-block-editor" aria-labelledby="pages-block-editor-title">
            <header class="pages-block-editor-header"><div><h3 id="pages-block-editor-title">Konten</h3><p>Susun dokumen dengan blok teks, daftar, callout, dan tabel.</p></div><span>{{ form.blocks.length }} blok</span></header>
            <div v-if="form.blocks.length === 0" class="pages-no-blocks">Dokumen kosong. Tambahkan blok pertama.</div>

            <article v-for="(block, index) in form.blocks" :key="block.key" class="pages-block-card">
              <header class="pages-block-toolbar">
                <select :value="block.type" aria-label="Jenis blok" :disabled="block.type === 'image'" @change="changeBlockType(index, $event.target.value)">
                  <option v-for="option in blockTypeOptions" :key="option.value" :value="option.value">{{ option.label }}</option>
                  <option v-if="block.type === 'image'" value="image">Gambar</option>
                </select>
                <div class="pages-block-reorder"><button type="button" aria-label="Pindahkan blok ke atas" :disabled="index === 0" @click="moveBlock(index, -1)">↑</button><button type="button" aria-label="Pindahkan blok ke bawah" :disabled="index === form.blocks.length - 1" @click="moveBlock(index, 1)">↓</button><button v-if="block.type !== 'image' || block.pendingFile" type="button" aria-label="Hapus blok" @click="form.blocks.splice(index, 1)">×</button></div>
              </header>

              <div v-if="block.type === 'heading'" class="pages-block-input"><select v-model="block.level" aria-label="Level heading"><option :value="1">Heading 1</option><option :value="2">Heading 2</option><option :value="3">Heading 3</option></select><input v-model="block.text" placeholder="Judul bagian" /></div>
              <textarea v-else-if="['paragraph', 'quote', 'callout'].includes(block.type)" v-model="block.text" rows="3" :placeholder="block.type === 'quote' ? 'Tulis kutipan' : block.type === 'callout' ? 'Tulis catatan penting' : 'Tulis isi paragraf'"></textarea>
              <label v-if="block.type === 'callout'" class="pages-callout-variant"><span>Gaya catatan</span><select v-model="block.variant"><option value="info">Informasi</option><option value="warning">Peringatan</option><option value="success">Berhasil</option></select></label>
              <textarea v-else-if="['bullet_list', 'ordered_list'].includes(block.type)" v-model="block.itemsText" rows="4" placeholder="Satu item per baris"></textarea>
              <textarea v-else-if="block.type === 'table'" v-model="block.rowsText" rows="4" placeholder="Kolom 1 | Kolom 2&#10;Isi 1 | Isi 2"></textarea>
              <div v-else-if="block.type === 'image'" class="pages-image-block-summary">
                <template v-if="block.pendingFile"><strong>{{ block.pendingFile.name }}</strong><small> · {{ (block.pendingFile.size / 1000).toFixed(0) }} KB · diunggah saat halaman disimpan</small></template>
                <span v-else>Gambar ID {{ block.imageID }} sudah terhubung. Untuk menghapus gambar tersimpan, gunakan daftar media di halaman.</span>
                <label v-if="!block.imageID || block.pendingFile" class="pages-image-file"><input type="file" accept=".jpg,.jpeg,.png,.gif,.webp,.svg,image/jpeg,image/png,image/gif,image/webp,image/svg+xml" @change="selectImageForBlock(block, $event)" /><span>{{ block.pendingFile ? 'Ganti gambar' : '＋ Pilih gambar' }}</span></label>
                <input v-model="block.altText" maxlength="500" aria-label="Teks alternatif gambar" placeholder="Teks alternatif gambar" />
              </div>
              <div v-else-if="block.type === 'divider'" class="pages-divider-preview"><span></span>Pemisah bagian<span></span></div>
            </article>

            <div class="pages-add-block-row"><span>Tambah blok</span><button v-for="option in blockTypeOptions" :key="option.value" type="button" @click="addBlock(option.value)">＋ {{ option.label }}</button><button type="button" @click="addBlock('image')">＋ Gambar</button></div>
          </section>
          </section>

          <fieldset class="pages-linked-todo-fieldset">
            <legend>Hubungkan dengan To-Do <small>(opsional)</small></legend>
            <details class="pages-relation-dropdown">
              <summary>{{ todoSelectionLabel }}</summary>
              <div class="pages-relation-options">
                <input v-model="todoRelationSearch" class="pages-relation-search" type="search" placeholder="Cari task atau ID…" aria-label="Cari task untuk dihubungkan" />
                <p v-if="todoOptions.length === 0" class="pages-task-empty">Belum ada task yang dapat dihubungkan.</p>
                <p v-else-if="filteredTodoOptions.length === 0" class="pages-task-empty">Task tidak ditemukan.</p>
                <label v-for="todo in filteredTodoOptions" :key="todo.todo_id" class="pages-task-option"><input v-model="form.todoIDs" type="checkbox" :value="todo.todo_id" /><span>{{ todo.title }}</span><small>#{{ todo.todo_id }} · {{ todo.status.replace('_', ' ') }}</small></label>
              </div>
            </details>
          </fieldset>
          </div>

          <p v-if="errorMessage" class="pages-alert pages-alert-error" role="alert">{{ errorMessage }}</p>
          <footer class="pages-editor-actions"><button class="pages-secondary-button" type="button" @click="editorOpen = false">Batal</button><button class="pages-primary-button" type="submit" :disabled="saving">{{ saving ? "Menyimpan…" : editingPageID ? "Simpan perubahan" : "Buat halaman" }}</button></footer>
        </form>
      </section>
    </div>
  </main>
</template>

<script setup>
import PageCommands from "../components/PageCommands.vue";
import { isCommandTable } from "../utils/pageCommands.js";
import PageTopology from "../components/PageTopology.vue";
import { isTopologyTable } from "../utils/pageTopology.js";
import { can } from "../stores/permissions.js";
// onMounted memuat daftar dokumen dan task yang dapat ditautkan ke halaman.
import { computed, nextTick, onMounted, reactive, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { clearAuthSession } from "../stores/authSession.js";
import { pageDetailLocation, todoDetailLocation, workspaceItemID } from "../utils/workspaceLinks.js";
import { listTodos } from "../services/todoService.js";
import {
  createPage,
  deletePage,
  deletePageImage,
  getPage,
  getPageImage,
  listPages,
  setPageFavorite,
  updatePage,
  uploadPageImage,
} from "../services/pageService.js";

const router = useRouter();
const route = useRoute();
const pages = ref([]);
const todoOptions = ref([]);
const selectedPageID = ref(null);
const selectedPage = ref(null);
const guideSections = computed(() => {
  const blocks = selectedPage.value?.content?.blocks || [];
  if (!blocks.some(block => block.type === "table" && isCommandTable(block.data.rows))) return [];
  return blocks.flatMap((block, index) => block.type === "heading" && block.data.level === 2
    ? [{ index, title: block.data.text }] : []);
});

function goToSection(index) {
  const heading = document.getElementById("page-section-" + index);
  heading?.focus({ preventScroll: true });
  heading?.scrollIntoView({ block: "start" });
}

const imageURLs = ref({});
const loadingPages = ref(true);
const loadingDetail = ref(false);
const saving = ref(false);
const deletingImageID = ref(null);
const searchText = ref("");
const favoriteOnly = ref(false);
const errorMessage = ref("");
const successMessage = ref("");
const editorOpen = ref(false);
const libraryCollapsed = ref(false);
const todoRelationSearch = ref("");
const editingPageID = ref(null);
const detailRequestVersion = ref(0);
const nextBlockKey = ref(1);
const requestedPageID = computed(() => workspaceItemID(route.query.pageId));

// Isi filter lokal dan siapkan ID halaman yang dipilih dari hasil pencarian global.
watch(() => route.query.q, (value) => { searchText.value = typeof value === "string" ? value : ""; }, { immediate: true });

// Buka detail langsung dari API, termasuk halaman yang sedang tersembunyi oleh filter favorit.
watch(requestedPageID, (pageID) => {
  if (pageID) void selectPage(pageID);
}, { immediate: true });

watch(favoriteOnly, () => { void loadPages(null, Boolean(requestedPageID.value)); });

function openPage(pageID) {
  if (pageID === requestedPageID.value) return selectPage(pageID);
  return router.replace({ ...pageDetailLocation(pageID), query: { ...route.query, pageId: String(pageID) } });
}

// Form represents a versioned block document that the backend validates before saving.
const form = reactive({ title: "", todoIDs: [], blocks: [] });
// Batas editor disamakan dengan validasi Pages API agar payload tidak ditolak saat disimpan.
const MAX_PAGE_BLOCKS = 500;
const MAX_LIST_ITEMS = 500;
const MAX_TABLE_ROWS = 100;
const MAX_TABLE_COLUMNS = 30;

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
async function loadPages(preferredPageID = selectedPageID.value, listOnly = false) {
  const requestedAtStart = requestedPageID.value;
  loadingPages.value = true;
  errorMessage.value = "";
  try {
    pages.value = await listPages({ favoriteOnly: favoriteOnly.value });
    // Respons daftar yang datang belakangan tidak boleh mengganti dokumen dari tautan baru.
    if (listOnly || requestedPageID.value !== requestedAtStart) return;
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

// togglePageFavorite menyimpan favorit melalui API lalu menyegarkan list dan detail halaman.
async function togglePageFavorite(page) {
  errorMessage.value = "";
  try {
    await setPageFavorite(page.page_id, !page.is_favorite);
    if (requestedPageID.value === page.page_id) await selectPage(page.page_id);
    await loadPages(page.page_id, Boolean(requestedPageID.value));
  } catch (error) {
    await handleRequestError(error);
  }
}

// loadTodoOptions menyediakan task milik user untuk relasi opsional page-task.
async function loadTodoOptions() {
  try {
    todoOptions.value = await listTodos();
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

// URL dari penyimpanan hanya boleh memakai HTTP(S). Teks dokumen tetap dirender oleh Vue sebagai teks.
function safePageImageURL(value) {
  try {
    const parsed = new URL(value);
    return ["http:", "https:"].includes(parsed.protocol) && !parsed.username && !parsed.password
      ? parsed.href
      : "";
  } catch {
    return "";
  }
}

function hideUnavailableImage(imageID) {
  delete imageURLs.value[imageID];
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
    const detail = await getPage(pageID);
    if (requestVersion !== detailRequestVersion.value) return;
    selectedPage.value = detail;

    // Setiap URL gambar dibuat terpisah dan memiliki masa berlaku dari backend.
    const imageResults = await Promise.allSettled(
      (detail.images || []).map(async (image) => {
        const access = await getPageImage(pageID, image.image_id);
        return [image.image_id, safePageImageURL(access.access_url)];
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

// makeEditorBlock menormalisasi payload API menjadi data editor yang tetap berbentuk array.
function makeEditorBlock(block = { type: "paragraph", data: { text: "" } }) {
  const data = block.data || {};
  const listItems = Array.isArray(data.items) && data.items.length ? [...data.items] : [""];
  const rows = Array.isArray(data.rows) && data.rows.length
    ? data.rows.map((row) => [...row])
    : [["Kolom 1", "Kolom 2"], ["", ""]];
  const columnCount = Math.max(1, ...rows.map((row) => row.length));

  // Samakan jumlah kolom setiap baris supaya tabel dapat diedit seperti grid sungguhan.
  for (const row of rows) {
    while (row.length < columnCount) row.push("");
  }

  return {
    key: nextBlockKey.value++,
    type: block.type,
    text: data.text || "",
    level: data.level || 2,
    variant: data.variant || "info",
    items: listItems,
    rows,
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
  if (form.blocks.length >= MAX_PAGE_BLOCKS) return;
  const block = makeEditorBlock({ type, data: {} });
  if (type === "heading") block.level = 2;
  if (type === "callout") block.variant = "info";
  form.blocks.push(block);
}

// insertListItem menambah item berikutnya dengan Enter dan langsung memindahkan fokus ke item baru.
async function insertListItem(block, index, event) {
  if (block.items.length >= MAX_LIST_ITEMS) return;
  block.items.splice(index + 1, 0, "");
  await nextTick();
  event.target.closest(".pages-editable-list")?.querySelector(`[data-list-index="${index + 1}"]`)?.focus();
}

// removeListItem menghapus baris daftar tanpa membiarkan editor kehilangan input terakhirnya.
function removeListItem(block, index) {
  if (block.items.length === 1) {
    block.items[0] = "";
    return;
  }
  block.items.splice(index, 1);
}

// addTableRow membuat baris kosong dengan jumlah kolom yang sama dengan header tabel.
function addTableRow(block) {
  if (block.rows.length >= MAX_TABLE_ROWS) return false;
  block.rows.push(Array(block.rows[0]?.length || 1).fill(""));
  return true;
}

// addTableColumn menambahkan sel kosong di setiap baris agar bentuk grid tetap konsisten.
function addTableColumn(block) {
  if ((block.rows[0]?.length || 0) >= MAX_TABLE_COLUMNS) return;
  block.rows.forEach((row) => row.push(""));
}

// removeTableRow menghapus baris isi terakhir dan menjaga baris header tetap ada.
function removeTableRow(block) {
  if (block.rows.length > 2) block.rows.pop();
}

// removeTableColumn menghapus kolom terakhir tanpa membuat tabel kehilangan seluruh kolom.
function removeTableColumn(block) {
  if ((block.rows[0]?.length || 0) > 1) block.rows.forEach((row) => row.pop());
}

// focusNextTableCell memindahkan Enter ke sel berikutnya dan menambah baris bila di sel terakhir.
async function focusNextTableCell(block, rowIndex, columnIndex, event) {
  let nextRow = rowIndex;
  let nextColumn = columnIndex + 1;
  const columnCount = block.rows[0]?.length || 1;

  if (nextColumn >= columnCount) {
    nextColumn = 0;
    nextRow += 1;
  }
  if (nextRow >= block.rows.length && !addTableRow(block)) return;

  await nextTick();
  event.target.closest(".pages-table-editor")
    ?.querySelector(`[data-table-cell="${nextRow}-${nextColumn}"]`)
    ?.focus();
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
          data: { items: block.items.map((item) => item.trim()).filter(Boolean) },
        };
      case "table":
        return {
          type: "table",
          data: { rows: block.rows.map((row) => row.map((cell) => cell.trim())) },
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
      ? await updatePage(editingPageID.value, body)
      : await createPage(body);
    // Upload sesudah page punya ID; PATCH berikut menambahkan blok image ke dokumen final.
    for (const block of imageBlocks) {
      const uploaded = await uploadPageImage(savedPage.page_id, block.pendingFile, block.altText.trim());
      block.imageID = uploaded.image_id;
      block.pendingFile = null;
    }
    if (imageBlocks.length) {
      await updatePage(savedPage.page_id, {
        content: { version: 1, blocks: serializeBlocks() },
      });
    }
    editorOpen.value = false;
    successMessage.value = editingPageID.value ? "Halaman berhasil diperbarui." : "Halaman berhasil dibuat.";
    await openPage(savedPage.page_id);
    await loadPages(null, true);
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
    await deletePage(selectedPage.value.page_id);
    successMessage.value = "Halaman berhasil dihapus.";
    if (requestedPageID.value) {
      const query = { ...route.query };
      delete query.pageId;
      await router.replace({ name: "dashboard-pages", query });
    }
    selectedPageID.value = null;
    await loadPages(null);
  } catch (error) {
    await handleRequestError(error);
  }
}

// removeImage menghapus gambar tersimpan melalui API lalu menghapus bloknya dari editor yang terbuka.
async function removeImage(image) {
  const imageName = image.original_filename || `ID ${image.image_id}`;
  if (!window.confirm(`Hapus gambar “${imageName}” dari halaman ini?`)) return;
  deletingImageID.value = image.image_id;
  errorMessage.value = "";
  try {
    const pageID = editingPageID.value || selectedPage.value?.page_id;
    if (!pageID) return;
    await deletePageImage(pageID, image.image_id);
    const blockIndex = form.blocks.findIndex((block) => block.imageID === image.image_id);
    if (blockIndex >= 0) form.blocks.splice(blockIndex, 1);
    successMessage.value = "Gambar berhasil dihapus.";
    await selectPage(pageID);
    await loadPages(null, true);
  } catch (error) {
    await handleRequestError(error);
  } finally {
    deletingImageID.value = null;
  }
}

// onMounted memuat dokumen dan task referensi secara paralel.
onMounted(() => {
  loadPages(null, Boolean(requestedPageID.value));
  loadTodoOptions();
});
</script>

<template>
  <main class="pages-workspace" :class="{ 'pages-library-is-collapsed': libraryCollapsed }">
    <aside class="pages-library" :class="{ 'pages-library-collapsed': libraryCollapsed }" aria-label="Daftar halaman">
      <header class="pages-library-header">
        <div><p class="pages-eyebrow">KEVINSIDE WORKSPACE</p><h1>Pages</h1></div>
        <button class="pages-collapse-button" type="button" :aria-expanded="!libraryCollapsed" :aria-label="libraryCollapsed ? 'Perluas daftar halaman' : 'Ringkas daftar halaman'" :title="libraryCollapsed ? 'Perluas daftar halaman' : 'Ringkas daftar halaman'" @click="libraryCollapsed = !libraryCollapsed">{{ libraryCollapsed ? '›' : '‹' }}</button>
        <button v-if="can('pages', 'create')" class="pages-create-button" type="button" aria-label="Buat halaman baru" title="Buat halaman baru" @click="openEditor()">＋</button>
      </header>

      <label class="pages-search"><span aria-hidden="true">⌕</span><input v-model="searchText" type="search" placeholder="Cari halaman" aria-label="Cari halaman" /></label>
      <button class="pages-favorite-filter" :class="{ 'is-active': favoriteOnly }" type="button" :aria-pressed="favoriteOnly" @click="favoriteOnly = !favoriteOnly">★ {{ favoriteOnly ? "Favorit saya" : "Filter favorit" }}</button>
      <div class="pages-library-title"><span>HALAMAN SAYA</span><span>{{ filteredPages.length }}</span></div>

      <div v-if="loadingPages && pages.length === 0" class="pages-library-loading">Memuat halaman…</div>
      <div v-else-if="filteredPages.length === 0" class="pages-library-empty">Belum ada halaman.<button v-if="can('pages', 'create')" type="button" @click="openEditor()">Buat halaman pertama</button></div>
      <nav v-else class="pages-library-list">
        <button
          v-for="page in filteredPages"
          :key="page.page_id"
          type="button"
          class="pages-library-item"
          :class="{ 'is-selected': selectedPageID === page.page_id }"
          @click="openPage(page.page_id)"
        >
          <span class="pages-library-item-icon" aria-hidden="true">▤</span>
          <span class="pages-library-id">#{{ page.page_id }}</span>
          <span class="pages-library-item-copy"><strong>{{ page.title }}</strong><small>{{ pagePreview(page) }}</small><small class="pages-library-item-date">{{ formatDate(page.updated_at) }}</small></span>
          <span v-if="page.is_favorite" class="pages-favorite-star" aria-label="Favorit">★</span>
        </button>
      </nav>
      <footer class="pages-library-footer">Dokumen pribadi Anda</footer>
    </aside>

    <section class="pages-main-panel">
      <p v-if="errorMessage" class="pages-alert pages-alert-error" role="alert">{{ errorMessage }}</p>
      <p v-if="successMessage" class="pages-alert pages-alert-success" role="status">{{ successMessage }}</p>

      <div v-if="loadingDetail && !selectedPage" class="pages-detail-state" role="status">Memuat halaman…</div>
      <div v-else-if="!selectedPage" class="pages-detail-state pages-welcome-state">
        <div class="pages-welcome-icon" aria-hidden="true">▤</div>
        <p class="pages-eyebrow">YOUR KNOWLEDGE SPACE</p>
        <h2>Catat ide dan susun pengetahuan Anda.</h2>
        <p>Buat halaman pertama untuk menyimpan catatan, daftar, tabel, dan gambar.</p>
        <button v-if="can('pages', 'create')" class="pages-primary-button" type="button" @click="openEditor()">＋ Buat halaman</button>
      </div>

      <article v-else class="page-document">
        <header class="page-document-header">
          <div class="page-document-title-wrap"><p class="pages-eyebrow">HALAMAN · {{ selectedPage.page_id }}</p><h2>{{ selectedPage.title }}</h2><p class="page-document-updated">Diperbarui {{ formatDate(selectedPage.updated_at) }}</p></div>
          <div class="page-document-actions">
            <button v-if="can('pages', 'edit')" class="pages-secondary-button" type="button" :aria-pressed="selectedPage.is_favorite" @click="togglePageFavorite(selectedPage)">{{ selectedPage.is_favorite ? "★ Favorit" : "☆ Favorit" }}</button>
            <button v-if="can('pages', 'edit')" class="pages-secondary-button" type="button" @click="openEditor(selectedPage)">Edit</button>
            <button v-if="can('pages', 'delete')" class="pages-delete-button" type="button" @click="removeSelectedPage">Hapus</button>
          </div>
        </header>

        <div v-if="selectedPage.linked_todos?.length" class="page-linked-todos">
          <span class="page-linked-label">TERHUBUNG KE TASK</span>
          <RouterLink v-for="todo in selectedPage.linked_todos" :key="todo.todo_id" :to="todoDetailLocation(todo.todo_id)" class="page-linked-todo">✓ {{ todo.title }}</RouterLink>
        </div>

        <div class="page-document-content">
          <details v-if="guideSections.length > 1" class="guide-sections">
            <summary>Daftar isi · Pilih langkah</summary>
            <div>
              <button v-for="section in guideSections" :key="section.index" type="button"
                @click="goToSection(section.index)">{{ section.title }}</button>
            </div>
          </details>
          <template v-for="(block, index) in selectedPage.content?.blocks || []" :key="`${block.type}-${index}`">
            <component v-if="block.type === 'heading'" :is="`h${block.data.level}`" :id="'page-section-' + index" tabindex="-1" class="page-content-heading">{{ block.data.text }}</component>
            <p v-else-if="block.type === 'paragraph'" class="page-content-paragraph">{{ block.data.text }}</p>
            <blockquote v-else-if="block.type === 'quote'" class="page-content-quote">{{ block.data.text }}</blockquote>
            <aside v-else-if="block.type === 'callout'" class="page-content-callout" :class="`callout-${block.data.variant || 'info'}`">{{ block.data.text }}</aside>
            <ul v-else-if="block.type === 'bullet_list'" class="page-content-list"><li v-for="(item, itemIndex) in block.data.items" :key="itemIndex">{{ item }}</li></ul>
            <ol v-else-if="block.type === 'ordered_list'" class="page-content-list"><li v-for="(item, itemIndex) in block.data.items" :key="itemIndex">{{ item }}</li></ol>
            <PageCommands v-else-if="block.type === 'table' && isCommandTable(block.data.rows)" :key="selectedPage.page_id + '-' + index" :rows="block.data.rows" />
            <PageTopology v-else-if="block.type === 'table' && isTopologyTable(block.data.rows)" :rows="block.data.rows" />
            <div v-else-if="block.type === 'table'" class="page-content-table-wrap"><table class="page-content-table"><tbody><tr v-for="(row, rowIndex) in block.data.rows" :key="rowIndex"><template v-for="(cell, cellIndex) in row" :key="cellIndex"><th v-if="rowIndex === 0">{{ cell }}</th><td v-else>{{ cell }}</td></template></tr></tbody></table></div>
            <hr v-else-if="block.type === 'divider'" class="page-content-divider" />
            <figure v-else-if="block.type === 'image'" class="page-content-image">
              <img v-if="imageURLs[block.data.image_id]" :src="imageURLs[block.data.image_id]" :alt="block.data.alt_text || ''" referrerpolicy="no-referrer" @error="hideUnavailableImage(block.data.image_id)" />
              <div v-else class="page-image-unavailable">Pratinjau gambar tidak tersedia.</div>
              <figcaption v-if="block.data.alt_text">{{ block.data.alt_text }}</figcaption>
            </figure>
          </template>
        </div>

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
              <div v-else-if="['bullet_list', 'ordered_list'].includes(block.type)" class="pages-editable-list-wrap">
                <component :is="block.type === 'ordered_list' ? 'ol' : 'ul'" class="pages-editable-list">
                  <li v-for="(item, itemIndex) in block.items" :key="itemIndex">
                    <div class="pages-editable-list-row">
                      <input
                        v-model="block.items[itemIndex]"
                        :data-list-index="itemIndex"
                        :aria-label="`Item ${itemIndex + 1}`"
                        placeholder="Tulis item daftar"
                        @keydown.enter.prevent="insertListItem(block, itemIndex, $event)"
                      />
                      <button type="button" :aria-label="`Hapus item ${itemIndex + 1}`" @click="removeListItem(block, itemIndex)">×</button>
                    </div>
                  </li>
                </component>
                <button class="pages-inline-add-button" type="button" :disabled="block.items.length >= MAX_LIST_ITEMS" @click="block.items.push('')">＋ Tambah item</button>
              </div>
              <div v-else-if="block.type === 'table'" class="pages-table-editor">
                <table class="pages-editable-table">
                  <tbody>
                    <tr v-for="(row, rowIndex) in block.rows" :key="rowIndex">
                      <template v-for="(cell, cellIndex) in row" :key="cellIndex">
                        <th v-if="rowIndex === 0">
                          <input v-model="block.rows[rowIndex][cellIndex]" :data-table-cell="`${rowIndex}-${cellIndex}`" :aria-label="`Judul kolom ${cellIndex + 1}`" placeholder="Nama kolom" @keydown.enter.prevent="focusNextTableCell(block, rowIndex, cellIndex, $event)" />
                        </th>
                        <td v-else>
                          <input v-model="block.rows[rowIndex][cellIndex]" :data-table-cell="`${rowIndex}-${cellIndex}`" :aria-label="`Baris ${rowIndex}, kolom ${cellIndex + 1}`" placeholder="Isi sel" @keydown.enter.prevent="focusNextTableCell(block, rowIndex, cellIndex, $event)" />
                        </td>
                      </template>
                    </tr>
                  </tbody>
                </table>
                <div class="pages-table-actions">
                  <button class="pages-inline-add-button" type="button" :disabled="block.rows.length >= MAX_TABLE_ROWS" @click="addTableRow(block)">＋ Baris</button>
                  <button class="pages-inline-add-button" type="button" :disabled="block.rows[0].length >= MAX_TABLE_COLUMNS" @click="addTableColumn(block)">＋ Kolom</button>
                  <button class="pages-inline-add-button" type="button" :disabled="block.rows.length <= 2" @click="removeTableRow(block)">− Baris terakhir</button>
                  <button class="pages-inline-add-button" type="button" :disabled="block.rows[0].length <= 1" @click="removeTableColumn(block)">− Kolom terakhir</button>
                </div>
                <small class="pages-editor-hint">Tekan Enter untuk berpindah sel; dari sel terakhir, baris baru akan dibuat.</small>
              </div>
              <div v-else-if="block.type === 'image'" class="pages-image-block-summary">
                <template v-if="block.pendingFile"><strong>{{ block.pendingFile.name }}</strong><small> · {{ (block.pendingFile.size / 1000).toFixed(0) }} KB · diunggah saat halaman disimpan</small></template>
                <span v-else>Gambar tersimpan (ID {{ block.imageID }}).</span>
                <label v-if="!block.imageID || block.pendingFile" class="pages-image-file"><input type="file" accept=".jpg,.jpeg,.png,.gif,.webp,.svg,image/jpeg,image/png,image/gif,image/webp,image/svg+xml" @change="selectImageForBlock(block, $event)" /><span>{{ block.pendingFile ? 'Ganti gambar' : '＋ Pilih gambar' }}</span></label>
                <input v-model="block.altText" maxlength="500" aria-label="Teks alternatif gambar" placeholder="Teks alternatif gambar" />
                <button v-if="can('pages', 'delete') && (block.imageID && !block.pendingFile)" class="pages-delete-button" type="button" :disabled="deletingImageID === block.imageID" @click="removeImage({ image_id: block.imageID })">{{ deletingImageID === block.imageID ? "Menghapus…" : "Hapus gambar" }}</button>
              </div>
              <div v-else-if="block.type === 'divider'" class="pages-divider-preview"><span></span>Pemisah bagian<span></span></div>
            </article>

            <div class="pages-add-block-row"><span>Tambah blok</span><button v-for="option in blockTypeOptions" :key="option.value" type="button" :disabled="form.blocks.length >= MAX_PAGE_BLOCKS" @click="addBlock(option.value)">＋ {{ option.label }}</button><button type="button" :disabled="form.blocks.length >= MAX_PAGE_BLOCKS" @click="addBlock('image')">＋ Gambar</button></div>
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

<style scoped>
.guide-sections { padding: 12px 16px; border: 1px solid #cddbf6; border-radius: 12px; color: #234b9e; }
.guide-sections summary { cursor: pointer; font-weight: 650; }
.guide-sections div { display: grid; gap: 6px; margin-top: 12px; }
.guide-sections button { padding: 9px 12px; border: 0; border-radius: 8px; background: #f1f5ff; color: inherit; text-align: left; cursor: pointer; overflow-wrap: anywhere; }
.guide-sections button:hover, .guide-sections button:focus-visible { background: #dae6ff; }
.guide-sections ~ .page-content-heading { scroll-margin-top: 5rem; }
@media print { .guide-sections { display: none; } }
</style>

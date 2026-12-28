<script setup>
import PageBlockEditor from "../components/PageBlockEditor.vue";
import PageDocumentContent from "../components/PageDocumentContent.vue";
import { makeEditorBlock, serializeBlocks } from "../utils/pageBlocks.js";
import { can } from "../stores/permissions.js";
// onMounted memuat daftar dokumen dan task yang dapat ditautkan ke halaman.
import { computed, onMounted, reactive, ref, watch } from "vue";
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

// openEditor menyiapkan form kosong atau memetakan dokumen terpilih ke daftar blok editable.
function openEditor(page = null) {
  errorMessage.value = "";
  successMessage.value = "";
  editingPageID.value = page?.page_id || null;
  form.title = page?.title || "";
  form.todoIDs = (page?.linked_todos || []).map((todo) => todo.todo_id);
  form.blocks = (page?.content?.blocks || []).map((block, index) => makeEditorBlock(block, index + 1));
  editorOpen.value = true;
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
    content: { version: 1, blocks: serializeBlocks(form.blocks) },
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
        content: { version: 1, blocks: serializeBlocks(form.blocks) },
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

        <PageDocumentContent :selected-page="selectedPage" :imageURLs="imageURLs" @image-error="hideUnavailableImage" />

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
            <PageBlockEditor v-model="form.blocks" :deletingImageID="deletingImageID"
              @error="errorMessage = $event" @remove-image="removeImage" />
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

<script setup>
import { can } from "../stores/permissions.js";
// SnippetPage presents shared and private command/code snippets for the signed-in user.
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from "vue";
import { workspaceItemID } from "../utils/workspaceLinks.js";
import { useRoute, useRouter } from "vue-router";
import { clearAuthSession } from "../stores/authSession.js";
import {
  createSnippet,
  createSnippetLanguage,
  deleteSnippet,
  listSnippets,
  listSnippetLanguages,
  setSnippetFavorite,
  updateSnippet,
} from "../services/snippetService.js";

const router = useRouter();
const snippets = ref([]);
const route = useRoute();
const selectedSnippetID = ref(workspaceItemID(route.query.snippetId));
const loading = ref(true);
const saving = ref(false);
const errorMessage = ref("");
const successMessage = ref("");
const editorOpen = ref(false);
const editingSnippetID = ref(null);
const favoriteOnly = ref(false);
const languages = ref([]);
const languageDialogOpen = ref(false);
const newLanguageName = ref("");
const addingLanguage = ref(false);
const searchText = ref("");
const languageFilter = ref("");
const visibilityFilter = ref("");
const copiedSnippetID = ref(null);
let searchTimer;
let loadSequence = 0;

const form = reactive({
  visibility: "private",
  language: "go",
  title: "",
  description: "",
  content: "",
  tags: "",
});

// Selection is derived from the current result list to avoid stale detail after filtering.
const selectedSnippet = computed(() =>
  snippets.value.find((snippet) => snippet.snippet_id === selectedSnippetID.value) || null,
);

// Debounce search/filter changes and discard older responses so typing cannot reorder results.
watch([searchText, languageFilter, visibilityFilter, favoriteOnly], () => {
  window.clearTimeout(searchTimer);
  searchTimer = window.setTimeout(() => loadSnippets(), 220);
});

// loadSnippets requests the API filters and keeps the selected item if it remains visible.
async function loadSnippets(preferredID = selectedSnippetID.value) {
  const sequence = ++loadSequence;
  loading.value = true;
  errorMessage.value = "";
  try {
    const result = await listSnippets({
      q: searchText.value.trim(),
      language: languageFilter.value,
      visibility: visibilityFilter.value,
      favoriteOnly: favoriteOnly.value,
    });
    if (sequence !== loadSequence) return;
    snippets.value = result;
    selectedSnippetID.value = result.some((item) => item.snippet_id === preferredID)
      ? preferredID
      : result[0]?.snippet_id || null;
  } catch (error) {
    if (sequence === loadSequence) await handleRequestError(error);
  } finally {
    if (sequence === loadSequence) loading.value = false;
  }
}

// A single handler keeps API errors readable and expires invalid browser sessions.
async function handleRequestError(error) {
  errorMessage.value = error.message || "Permintaan Snippets gagal.";
  if (error.status === 401) {
    clearAuthSession();
    await router.replace({ name: "login" });
  }
}

// openEditor initializes a blank form or copies an owned snippet into the edit form.
function openEditor(snippet = null) {
  errorMessage.value = "";
  successMessage.value = "";
  editingSnippetID.value = snippet?.snippet_id || null;
  Object.assign(form, {
    visibility: snippet?.visibility || "private",
    language: snippet?.language || "go",
    title: snippet?.title || "",
    description: snippet?.description || "",
    content: snippet?.content || "",
    tags: (snippet?.tags || []).join(", "),
  });
  editorOpen.value = true;
}

// saveSnippet validates required fields and selects POST or PATCH from the edit state.
async function saveSnippet() {
  if (!form.title.trim() || !form.content.trim()) {
    errorMessage.value = "Judul dan isi snippet wajib diisi.";
    return;
  }
  saving.value = true;
  errorMessage.value = "";
  successMessage.value = "";
  const body = {
    visibility: form.visibility,
    language: form.language,
    title: form.title.trim(),
    description: form.description.trim(),
    content: form.content.trim(),
    tags: form.tags.split(",").map((tag) => tag.trim()).filter(Boolean),
  };
  try {
    const saved = editingSnippetID.value
      ? await updateSnippet(editingSnippetID.value, body)
      : await createSnippet(body);
    editorOpen.value = false;
    successMessage.value = editingSnippetID.value ? "Snippet berhasil diperbarui." : "Snippet berhasil dibuat.";
    await loadSnippets(saved.snippet_id);
  } catch (error) {
    await handleRequestError(error);
  } finally {
    saving.value = false;
  }
}

// removeSnippet confirms before placing a user-owned snippet in Trash.
async function removeSnippet(snippet) {
  if (!window.confirm("Pindahkan snippet “" + snippet.title + "” ke Trash?")) return;
  errorMessage.value = "";
  successMessage.value = "";
  try {
    await deleteSnippet(snippet.snippet_id);
    successMessage.value = "Snippet dipindahkan ke Trash.";
    await loadSnippets(null);
  } catch (error) {
    await handleRequestError(error);
  }
}

// toggleFavorite changes only the current user's favorite relation.
async function toggleFavorite(snippet) {
  errorMessage.value = "";
  successMessage.value = "";
  try {
    await setSnippetFavorite(snippet.snippet_id, !snippet.is_favorite);
    await loadSnippets(snippet.snippet_id);
  } catch (error) {
    await handleRequestError(error);
  }
}

// copyContent writes the code to the clipboard without executing or transforming it.
async function copyContent(snippet) {
  try {
    await navigator.clipboard.writeText(snippet.content);
    copiedSnippetID.value = snippet.snippet_id;
    window.setTimeout(() => {
      if (copiedSnippetID.value === snippet.snippet_id) copiedSnippetID.value = null;
    }, 1600);
  } catch {
    errorMessage.value = "Clipboard tidak tersedia. Pilih dan salin isi snippet secara manual.";
  }
}

function languageLabel(value) {
  return languages.value.find((language) => language.code === value)?.name || value;
}

// loadLanguages memuat katalog database sebelum editor menampilkan pilihan bahasa.
async function loadLanguages() {
  try {
    const result = await listSnippetLanguages();
    languages.value = Array.isArray(result) ? result : [];
    if (!languages.value.some((language) => language.code === form.language)) {
      form.language = languages.value[0]?.code || "";
    }
  } catch (error) {
    await handleRequestError(error);
  }
}

// saveLanguage menambahkan bahasa global dan langsung memilihnya pada snippet yang sedang diedit.
async function saveLanguage() {
  const name = newLanguageName.value.trim();
  if (!name) { errorMessage.value = "Nama bahasa wajib diisi."; return; }
  addingLanguage.value = true;
  errorMessage.value = "";
  try {
    const language = await createSnippetLanguage(name);
    languages.value = [...languages.value, language].sort((left, right) => left.name.localeCompare(right.name));
    languageFilter.value = language.code;
    form.language = language.code;
    newLanguageName.value = "";
    languageDialogOpen.value = false;
    successMessage.value = `Bahasa ${language.name} tersedia untuk semua user.`;
  } catch (error) {
    await handleRequestError(error);
  } finally {
    addingLanguage.value = false;
  }
}

watch(() => route.query.snippetId, value => {
  const id = workspaceItemID(value);
  if (!id) return;
  selectedSnippetID.value = id;
  searchText.value = languageFilter.value = visibilityFilter.value = "";
  favoriteOnly.value = false;
  if (!selectedSnippet.value) void loadSnippets(id);
});
onMounted(async () => { await loadLanguages(); await loadSnippets(); });
onBeforeUnmount(() => window.clearTimeout(searchTimer));
</script>

<template>
  <main class="snippet-workspace">
    <aside class="snippet-library" aria-label="Daftar snippet">
      <header class="snippet-library-header">
        <div>
          <p class="snippet-eyebrow">KEVINSIDE WORKSPACE</p>
          <h1>Snippets</h1>
        </div>
        <button v-if="can('snippets', 'create')" class="snippet-create-button" type="button" aria-label="Buat snippet" title="Buat snippet" @click="openEditor()">＋</button>
      </header>

      <label class="snippet-search">
        <span aria-hidden="true">⌕</span>
        <input v-model="searchText" type="search" placeholder="Cari command, kode, atau tag" aria-label="Cari snippet" />
      </label>

      <button v-if="can('snippets', 'create')" class="snippet-add-language" type="button" title="Tambah bahasa untuk semua user" aria-label="Tambah bahasa untuk semua user" @click="languageDialogOpen = true">＋ Bahasa</button>
      <div class="snippet-filter-row">
        <select v-model="languageFilter" aria-label="Filter bahasa">
          <option value="">Semua bahasa</option>
          <option v-for="language in languages" :key="language.code" :value="language.code">{{ language.name }}</option>
        </select>
        <select v-model="visibilityFilter" aria-label="Filter visibilitas">
          <option value="">Semua akses</option>
          <option value="private">Pribadi</option>
          <option value="shared">Shared</option>
        </select>
      </div>
      <button class="snippet-favorite-filter" :class="{ 'is-active': favoriteOnly }" type="button" :aria-pressed="favoriteOnly" @click="favoriteOnly = !favoriteOnly">
        <span aria-hidden="true">★</span> {{ favoriteOnly ? "Favorit saya" : "Tampilkan favorit" }}
      </button>

      <div class="snippet-library-heading"><span>HASIL</span><span>{{ snippets.length }}</span></div>
      <div v-if="loading && !snippets.length" class="snippet-list-state">Memuat snippets…</div>
      <div v-else-if="!snippets.length" class="snippet-list-state">
        Tidak ada snippet yang cocok.
        <button v-if="can('snippets', 'create')" type="button" @click="openEditor()">Buat snippet pertama</button>
      </div>
      <nav v-else class="snippet-list" aria-label="Hasil snippet">
        <button
          v-for="snippet in snippets"
          :key="snippet.snippet_id"
          type="button"
          class="snippet-list-item"
          :class="{ 'is-selected': selectedSnippetID === snippet.snippet_id }"
          @click="selectedSnippetID = snippet.snippet_id"
        >
          <span class="snippet-list-language">{{ languageLabel(snippet.language) }}</span>
          <span class="snippet-list-copy">
            <strong>{{ snippet.title }}</strong>
            <small>{{ snippet.description || `${snippet.visibility === "shared" ? "Shared" : "Pribadi"} · ${snippet.tags.slice(0, 3).join(" · ") || "Tanpa tag"}` }}</small>
          </span>
          <span v-if="snippet.is_favorite" class="snippet-star" aria-label="Favorit">★</span>
        </button>
      </nav>
    </aside>

    <section class="snippet-detail-panel">
      <p v-if="successMessage" class="snippet-alert is-success" role="status">{{ successMessage }}</p>
      <p v-if="errorMessage" class="snippet-alert is-error" role="alert">{{ errorMessage }}</p>

      <div v-if="selectedSnippet" class="snippet-document">
        <header class="snippet-document-header">
          <div class="snippet-document-title">
            <p class="snippet-eyebrow">SNIPPET #{{ selectedSnippet.snippet_id }} · {{ languageLabel(selectedSnippet.language) }}</p>
            <h2>{{ selectedSnippet.title }}</h2>
          </div>
          <div class="snippet-actions">
            <button v-if="can('snippets', 'edit')" class="snippet-action-button" type="button" :aria-pressed="selectedSnippet.is_favorite" :title="selectedSnippet.is_favorite ? 'Hapus dari favorit' : 'Tambahkan ke favorit'" @click="toggleFavorite(selectedSnippet)">
              {{ selectedSnippet.is_favorite ? "★ Favorit" : "☆ Favorit" }}
            </button>
            <button v-if="can('snippets', 'edit') && (selectedSnippet.is_editable)" class="snippet-action-button" type="button" @click="openEditor(selectedSnippet)">Edit</button>
            <button v-if="can('snippets', 'delete') && selectedSnippet.is_deletable" class="snippet-action-button is-danger" type="button" @click="removeSnippet(selectedSnippet)">Hapus</button>
          </div>
        </header>

        <div class="snippet-meta-row">
          <span class="snippet-visibility-badge" :class="{ 'is-shared': selectedSnippet.visibility === 'shared' }">
            {{ selectedSnippet.visibility === "shared" ? "Dapat dilihat semua user" : "Pribadi untuk saya" }}
          </span>
          <span v-if="!selectedSnippet.is_editable && selectedSnippet.visibility === 'shared'" class="snippet-readonly-label">Snippet bersama · akses baca</span>
          <div class="snippet-tags">
            <span v-for="tag in selectedSnippet.tags" :key="tag">#{{ tag }}</span>
          </div>
        </div>

        <section class="snippet-code-card" aria-label="Isi snippet">
          <header><span>ISI SNIPPET</span><button type="button" @click="copyContent(selectedSnippet)">{{ copiedSnippetID === selectedSnippet.snippet_id ? "Tersalin ✓" : "Salin" }}</button></header>
          <pre><code>{{ selectedSnippet.content }}</code></pre>
        </section>
        <section v-if="selectedSnippet.description" class="snippet-explanation" aria-label="Penjelasan snippet">
          <h3>Penjelasan</h3>
          <p>{{ selectedSnippet.description }}</p>
        </section>
        <p class="snippet-updated">Diperbarui {{ new Date(selectedSnippet.updated_at).toLocaleString("id-ID") }}</p>
      </div>

      <div v-else class="snippet-empty-detail">
        <span aria-hidden="true">⌘</span>
        <p class="snippet-eyebrow">SNIPPET LIBRARY</p>
        <h2>Simpan hal yang ingin kamu pakai lagi.</h2>
        <p>Command umum dan snippet milikmu tersedia dalam satu tempat yang bisa dicari dan disalin.</p>
        <button v-if="can('snippets', 'create')" type="button" @click="openEditor()">Buat snippet</button>
      </div>
    </section>

    <div v-if="editorOpen" class="snippet-editor-backdrop" @click.self="editorOpen = false">
      <section class="snippet-editor-dialog" role="dialog" aria-modal="true" aria-labelledby="snippet-editor-title">
        <header class="snippet-editor-header">
          <div><p class="snippet-eyebrow">SNIPPET LIBRARY</p><h2 id="snippet-editor-title">{{ editingSnippetID ? "Edit snippet" : "Snippet baru" }}</h2></div>
          <button class="snippet-close-button" type="button" aria-label="Tutup editor" @click="editorOpen = false">×</button>
        </header>
        <form class="snippet-editor-form" @submit.prevent="saveSnippet">
          <p v-if="errorMessage" class="snippet-alert is-error" role="alert">{{ errorMessage }}</p>
          <label class="snippet-field">Judul <b>*</b><input v-model="form.title" maxlength="160" required placeholder="Contoh: Jalankan Go tests" /></label>
          <div class="snippet-field-grid">
            <label class="snippet-field">Bahasa
              <select v-model="form.language" required>
                <option v-for="language in languages" :key="language.code" :value="language.code">{{ language.name }}</option>
              </select>
            </label>
            <label class="snippet-field">Visibilitas
              <select v-model="form.visibility" required>
                <option value="private">Pribadi</option>
                <option value="shared">Shared — bisa dilihat semua user</option>
              </select>
            </label>
          </div>
          <p class="snippet-visibility-help">Snippet shared dapat dilihat semua user yang login. Hanya pembuatnya yang dapat mengubah atau menghapusnya.</p>
          <label class="snippet-field">Deskripsi<textarea v-model="form.description" maxlength="500" rows="2" placeholder="Kegunaan atau catatan singkat" /></label>
          <label class="snippet-field">Command atau kode <b>*</b><textarea v-model="form.content" required maxlength="20000" rows="9" spellcheck="false" placeholder="Tulis command atau kode di sini" /></label>
          <label class="snippet-field">Tag <small>Pisahkan dengan koma</small><input v-model="form.tags" placeholder="go, test, development" /></label>
          <footer class="snippet-editor-actions">
            <button class="snippet-secondary-button" type="button" @click="editorOpen = false">Batal</button>
            <button class="snippet-primary-button" type="submit" :disabled="saving">{{ saving ? "Menyimpan…" : "Simpan snippet" }}</button>
          </footer>
        </form>
      </section>
    </div>
    <div v-if="languageDialogOpen" class="snippet-editor-backdrop" @click.self="languageDialogOpen = false">
      <section class="snippet-language-dialog" role="dialog" aria-modal="true" aria-labelledby="snippet-language-title">
        <header class="snippet-editor-header"><div><p class="snippet-eyebrow">KATALOG GLOBAL</p><h2 id="snippet-language-title">Tambah bahasa</h2></div><button class="snippet-close-button" type="button" aria-label="Tutup" @click="languageDialogOpen = false">×</button></header>
        <form class="snippet-language-form" @submit.prevent="saveLanguage">
          <p>Bahasa yang ditambahkan tersedia untuk semua pengguna KevInside.</p>
          <label class="snippet-field">Nama bahasa<input v-model="newLanguageName" maxlength="64" required autofocus placeholder="Contoh: Rust" /></label>
          <p v-if="errorMessage" class="snippet-alert is-error" role="alert">{{ errorMessage }}</p>
          <footer class="snippet-editor-actions"><button class="snippet-secondary-button" type="button" @click="languageDialogOpen = false">Batal</button><button class="snippet-primary-button" type="submit" :disabled="addingLanguage">{{ addingLanguage ? "Menyimpan…" : "Tambah bahasa" }}</button></footer>
        </form>
      </section>
    </div>
  </main>
</template>

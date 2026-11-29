<script setup>
// GlobalSearch menyediakan pencarian lintas To-Do dan Pages dari semua halaman login.
import { computed, onBeforeUnmount, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { searchWorkspace } from "../services/searchService.js";
import { clearAuthSession } from "../stores/authSession.js";

const router = useRouter();
const query = ref("");
const results = ref({ todos: [], pages: [] });
const loading = ref(false);
const errorMessage = ref("");
const expanded = ref(false);
let debounceTimer;
let requestSequence = 0;

const hasResults = computed(() => results.value.todos.length + results.value.pages.length > 0);

// Debounce menggabungkan ketikan cepat menjadi satu request dan sequence mencegah hasil lama menimpa hasil baru.
watch(query, (value) => {
  // Perubahan terbaru membatalkan respons request sebelumnya, termasuk selama jeda debounce.
  const sequence = ++requestSequence;
  window.clearTimeout(debounceTimer);
  const searchTerm = value.trim();
  results.value = { todos: [], pages: [] };
  errorMessage.value = "";
  if (searchTerm.length < 2) {
    loading.value = false;
    return;
  }
  debounceTimer = window.setTimeout(async () => {
    loading.value = true;
    try {
      const response = await searchWorkspace(searchTerm);
      if (sequence === requestSequence) results.value = response;
    } catch (error) {
      if (error.status === 401) {
        clearAuthSession();
        await router.replace({ name: "login" });
      } else {
        if (sequence === requestSequence) errorMessage.value = "Pencarian belum dapat dimuat.";
      }
    } finally {
      if (sequence === requestSequence) loading.value = false;
    }
  }, 280);
});

// Hentikan timer saat komponen dilepas agar tidak ada request tertunda setelah navigasi.
onBeforeUnmount(() => window.clearTimeout(debounceTimer));

// Buka halaman tujuan dan kirim kata kunci agar daftar lokal menampilkan item yang dipilih.
async function openResult(kind, item) {
  const route = kind === "todo" ? "dashboard-todo" : "dashboard-pages";
  const params = kind === "todo"
    ? { q: item.title, todoId: String(item.todo_id) }
    : { q: item.title, pageId: String(item.page_id) };
  expanded.value = false;
  query.value = "";
  await router.push({ name: route, query: params });
}

// Klik close membersihkan panel hasil tanpa menghapus teks pencarian yang sudah dimasukkan.
function closeResults() {
  expanded.value = false;
}
</script>

<template>
  <div class="global-search" @keydown.esc="closeResults">
    <label class="global-search-field">
      <span aria-hidden="true">⌕</span>
      <input
        v-model="query"
        type="search"
        maxlength="100"
        placeholder="Cari To-Do atau Pages…"
        aria-label="Cari To-Do dan Pages"
        aria-autocomplete="list"
        :aria-expanded="expanded"
        @focus="expanded = true"
      />
      <button v-if="query" type="button" aria-label="Hapus pencarian" @click="query = ''">×</button>
    </label>

    <section v-if="expanded && query.trim().length >= 2" class="global-search-results" aria-label="Hasil pencarian">
      <p v-if="loading" class="global-search-state">Mencari To-Do dan Pages…</p>
      <p v-else-if="errorMessage" class="global-search-state is-error">{{ errorMessage }}</p>
      <p v-else-if="!hasResults" class="global-search-state">Tidak ada hasil untuk “{{ query.trim() }}”.</p>
      <template v-else>
        <section v-if="results.todos?.length" class="global-search-group">
          <h2>To-Do <span>{{ results.todos.length }}</span></h2>
          <button v-for="todo in results.todos" :key="todo.todo_id" type="button" class="global-search-result" @click="openResult('todo', todo)">
            <span class="global-search-result-icon" aria-hidden="true">✓</span>
            <span class="global-search-result-copy">
              <strong>{{ todo.title }}</strong>
              <small>#{{ todo.todo_id }} · {{ todo.status.replaceAll('_', ' ') }}</small>
              <small v-if="todo.links?.length" class="global-search-result-links">
                Tautan: {{ todo.links.map((link) => link.title || link.url || `Pages #${link.page_id}`).join(' · ') }}
              </small>
            </span>
            <span aria-hidden="true">↗</span>
          </button>
        </section>
        <section v-if="results.pages?.length" class="global-search-group">
          <h2>Pages <span>{{ results.pages.length }}</span></h2>
          <button v-for="page in results.pages" :key="page.page_id" type="button" class="global-search-result" @click="openResult('page', page)">
            <span class="global-search-result-icon" aria-hidden="true">▤</span>
            <span class="global-search-result-copy">
              <strong>{{ page.title }}</strong>
              <small>#{{ page.page_id }} · {{ new Date(page.updated_at).toLocaleDateString('id-ID') }}</small>
              <small v-if="page.linked_todos?.length" class="global-search-result-links">
                To-Do terkait: {{ page.linked_todos.map((todo) => todo.title).join(' · ') }}
              </small>
            </span>
            <span aria-hidden="true">↗</span>
          </button>
        </section>
      </template>
      <footer class="global-search-footer">Termasuk judul, isi, Pages terkait, dan tautan publik</footer>
    </section>

    <button v-if="expanded && query.trim().length >= 2" class="global-search-dismiss" type="button" aria-label="Tutup hasil pencarian" @click="closeResults"></button>
  </div>
</template>

<script setup>
import { nextTick } from "vue";
import { can } from "../stores/permissions.js";
import { makeEditorBlock } from "../utils/pageBlocks.js";

defineProps({ deletingImageID: Number });
const emit = defineEmits(["remove-image", "error"]);
const blocks = defineModel({ type: Array, required: true });
let nextKey = blocks.value.length + 1;
const MAX_PAGE_BLOCKS = 500;
const MAX_LIST_ITEMS = 500;
const MAX_TABLE_ROWS = 100;
const MAX_TABLE_COLUMNS = 30;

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

// addBlock menambahkan tipe blok yang dipilih pengguna ke posisi akhir dokumen.
function addBlock(type) {
  if (blocks.value.length >= MAX_PAGE_BLOCKS) return;
  blocks.value.push(makeEditorBlock({ type }, nextKey++));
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
    emit("error", "Ukuran gambar maksimal 1 MB.");
    return;
  }
  if (!/^image\/(jpeg|png|gif|webp|svg\+xml)$/.test(file.type)) {
    emit("error", "Pilih gambar JPG, PNG, GIF, WebP, atau SVG.");
    return;
  }
  emit("error", "");
  block.pendingFile = file;
  block.imageID = null;
}

// changeBlockType mengganti isi blok agar data lama tidak salah dibaca sebagai tipe baru.
function changeBlockType(index, type) {
  const previousKey = blocks.value[index].key;
  blocks.value.splice(index, 1, makeEditorBlock({ type }, previousKey));
}

// moveBlock mengubah urutan blok tanpa mengubah payload blok lain.
function moveBlock(index, direction) {
  const targetIndex = index + direction;
  if (targetIndex < 0 || targetIndex >= blocks.value.length) return;
  const [block] = blocks.value.splice(index, 1);
  blocks.value.splice(targetIndex, 0, block);
}
</script>

<template>
  <section class="pages-block-editor" aria-labelledby="pages-block-editor-title">
    <header class="pages-block-editor-header"><div><h3 id="pages-block-editor-title">Konten</h3><p>Susun dokumen dengan blok teks, daftar, callout, dan tabel.</p></div><span>{{ blocks.length }} blok</span></header>
    <div v-if="blocks.length === 0" class="pages-no-blocks">Dokumen kosong. Tambahkan blok pertama.</div>

    <article v-for="(block, index) in blocks" :key="block.key" class="pages-block-card">
      <header class="pages-block-toolbar">
        <select :value="block.type" aria-label="Jenis blok" :disabled="block.type === 'image'" @change="changeBlockType(index, $event.target.value)">
          <option v-for="option in blockTypeOptions" :key="option.value" :value="option.value">{{ option.label }}</option>
          <option v-if="block.type === 'image'" value="image">Gambar</option>
        </select>
        <div class="pages-block-reorder"><button type="button" aria-label="Pindahkan blok ke atas" :disabled="index === 0" @click="moveBlock(index, -1)">↑</button><button type="button" aria-label="Pindahkan blok ke bawah" :disabled="index === blocks.length - 1" @click="moveBlock(index, 1)">↓</button><button v-if="block.type !== 'image' || block.pendingFile" type="button" aria-label="Hapus blok" @click="blocks.splice(index, 1)">×</button></div>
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
        <button v-if="can('pages', 'delete') && (block.imageID && !block.pendingFile)" class="pages-delete-button" type="button" :disabled="deletingImageID === block.imageID" @click="emit('remove-image', { image_id: block.imageID })">{{ deletingImageID === block.imageID ? "Menghapus…" : "Hapus gambar" }}</button>
      </div>
      <div v-else-if="block.type === 'divider'" class="pages-divider-preview"><span></span>Pemisah bagian<span></span></div>
    </article>

    <div class="pages-add-block-row"><span>Tambah blok</span><button v-for="option in blockTypeOptions" :key="option.value" type="button" :disabled="blocks.length >= MAX_PAGE_BLOCKS" @click="addBlock(option.value)">＋ {{ option.label }}</button><button type="button" :disabled="blocks.length >= MAX_PAGE_BLOCKS" @click="addBlock('image')">＋ Gambar</button></div>
  </section>
</template>

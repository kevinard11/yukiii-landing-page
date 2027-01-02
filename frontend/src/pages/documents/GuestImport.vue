<script setup>
import { ref } from "vue";
import { guestNames, appendGuests } from "./guests.js";
const props = defineProps({ label: String, rows: Array });
const emit = defineEmits(["update:rows"]);
const text = ref(""),
  error = ref(""),
  panel = ref();
async function read(input) {
  const file = input.files[0];
  if (!file) return;
  input.value = "";
  try {
    if (file.size > 256 * 1024) throw Error("CSV maksimal 256 KB.");
    const content = new TextDecoder("utf-8", { fatal: true }).decode(await file.arrayBuffer());
    const names = guestNames(content, true);
    if (!names.length) throw Error("CSV belum berisi nama.");
    text.value = [text.value, ...names].filter(Boolean).join("\n");
    error.value = "";
  } catch (e) {
    error.value = e instanceof TypeError ? "Gunakan CSV berformat UTF-8." : e.message;
  }
}
function add() {
  try {
    emit("update:rows", appendGuests(props.rows, guestNames(text.value)));
    text.value = error.value = "";
    panel.value.open = false;
  } catch (e) {
    error.value = e.message;
  }
}
</script>
<template>
  <details ref="panel">
    <summary>Tempel daftar atau impor CSV</summary>
    <label
      >CSV {{ label }} · satu kolom atau kolom Nama
      <input type="file" accept=".csv,text/csv" @change="read($event.target)" />
    </label>
    <label
      >Daftar {{ label }} · satu nama per baris
      <textarea v-model="text" rows="5" placeholder="Tempel atau ketik nama, lalu tekan Enter" />
    </label>
    <p v-if="error" role="alert">{{ error }}</p>
    <button type="button" :disabled="!text.trim()" @click="add">
      Tambahkan {{ guestNames(text).length }} nama
    </button>
  </details>
</template>
<style scoped>
details {
  background: #f1f6fa;
  padding: 12px;
  border-radius: 10px;
  margin: 10px 0;
  font-size: 13px;
}
summary,
button {
  cursor: pointer;
  font-weight: 650;
}
label,
input,
textarea {
  display: block;
  margin: 10px 0;
  width: 100%;
  box-sizing: border-box;
}
textarea,
button {
  font: inherit;
  border-radius: 7px;
  padding: 9px;
  border: 1px solid #ccdbe5;
}
button {
  background: #066d61;
  color: white;
}
button:disabled {
  opacity: 0.55;
}
[role="alert"] {
  color: #a52529;
}
</style>

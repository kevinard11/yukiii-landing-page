<script setup>
import {
  computed,
  onBeforeUnmount,
  onMounted,
  ref,
  shallowRef,
  watchEffect,
} from "vue";
import { message, paint, readImage } from "./watermark.js";

const defaults = () => ({
  custom: false,
  file: "",
  day: "",
  who: "",
  requested: "",
  text: "",
});
const placement = () => ({ angle: -26, size: 92, opacity: 42, x: 50, y: 50 });
const controls = [
  ["angle", "Kemiringan", -75, 75],
  ["size", "Ukuran", 20, 98],
  ["opacity", "Kepekatan", 10, 85],
  ["x", "Horizontal", 0, 100],
  ["y", "Vertikal", 0, 100],
];
const details = ref(defaults()),
  style = ref(placement()),
  format = ref("png");
const source = shallowRef(null),
  preview = ref(),
  pad = ref(),
  drawing = ref(false),
  ink = ref(false);
const error = ref(""),
  loading = ref(false),
  saving = ref(false);
const text = computed(() => message(details.value));
let generation = 0,
  pointer = null;
watchEffect(() => {
  if (preview.value && source.value)
    paint(
      preview.value,
      source.value,
      text.value,
      style.value,
      format.value !== "png",
    );
});

function clearImage(draw = false) {
  generation++;
  pointer = null;
  if (source.value) source.value.width = 0;
  if (preview.value) preview.value.width = 0;
  source.value = null;
  loading.value = saving.value = ink.value = false;
  error.value = "";
  drawing.value = draw;
  if (pad.value) pad.value.width = 1400;
}
function reset() {
  clearImage();
  details.value = defaults();
  style.value = placement();
  format.value = "png";
}
onMounted(() => window.addEventListener("pagehide", reset));
onBeforeUnmount(() => {
  window.removeEventListener("pagehide", reset);
  reset();
});

async function choose(event) {
  const [file] = event.target.files;
  event.target.value = "";
  if (!file) return;
  clearImage();
  const id = generation;
  loading.value = true;
  try {
    const image = await readImage(file);
    if (id === generation) source.value = image;
  } catch (e) {
    if (id === generation)
      error.value =
        e.name === "Error"
          ? e.message
          : "Gambar tidak dapat dibaca. Coba file lain.";
  } finally {
    if (id === generation) loading.value = false;
  }
}
function stroke(event) {
  const canvas = pad.value,
    ctx = canvas.getContext("2d"),
    rect = canvas.getBoundingClientRect();
  const x = ((event.clientX - rect.left) * canvas.width) / rect.width,
    y = ((event.clientY - rect.top) * canvas.height) / rect.height;
  if (event.type === "pointerdown" && pointer === null && event.button === 0) {
    pointer = event.pointerId;
    canvas.setPointerCapture(pointer);
    ctx.lineWidth = 9;
    ctx.lineCap = ctx.lineJoin = "round";
    ctx.beginPath();
    ctx.moveTo(x, y);
  }
  if (pointer !== event.pointerId) return;
  ctx.lineTo(x, y);
  ctx.stroke();
  ctx.beginPath();
  ctx.moveTo(x, y);
  ink.value = true;
}
function finish() {
  pointer = null;
}
function useDrawing() {
  source.value = pad.value;
  drawing.value = false;
}
function download() {
  const id = generation,
    ext = format.value;
  saving.value = true;
  error.value = "";
  try {
    preview.value.toBlob(
      (blob) => {
        if (id !== generation) return;
        saving.value = false;
        if (!blob) {
          error.value = "Gagal menyiapkan unduhan.";
          return;
        }
        const a = document.createElement("a");
        const url = URL.createObjectURL(blob);
        a.href = url;
        a.download = "watermark-tte." + ext;
        a.click();
        setTimeout(() => URL.revokeObjectURL(url), 1000);
      },
      ext === "png" ? "image/png" : "image/jpeg",
      0.95,
    );
  } catch {
    saving.value = false;
    error.value = "Gambar ini tidak dapat diekspor. Coba PNG atau JPG.";
  }
}
</script>
<template>
  <section class="tte">
    <RouterLink v-if="!$route.meta.requiresAuth" to="/playground"
      >← Playground</RouterLink
    >
    <header>
      <span class="mark">✒</span>
      <div>
        <h1>Watermark TTE</h1>
        <p>Beri batas penggunaan pada gambar tanda tanganmu.</p>
      </div>
    </header>
    <p class="privacy">
      <strong>Privat di perangkatmu.</strong> Gambar, coretan, dan teks hanya
      diproses di browser. KevInside tidak mengirim atau menyimpannya di server,
      MinIO, maupun penyimpanan browser. Pilih Batal untuk membersihkan editor.
      Hanya hasil yang kamu unduh yang disimpan.
    </p>
    <div class="layout">
      <div class="panel">
        <h2>01 Tanda tangan</h2>
        <div class="row">
          <label class="pick"
            >Pilih gambar<input
              type="file"
              accept=".jpg,.jpeg,.png,.svg"
              @change="choose"
          /></label>
          <button @click="clearImage(true)">Gambar sendiri</button>
        </div>
        <p>PNG, SVG, JPG, JPEG · Maks. 10 MB</p>
        <h2>02 Isi watermark</h2>
        <div class="row">
          <button
            :aria-pressed="!details.custom"
            @click="details.custom = false"
          >
            Template
          </button>
          <button :aria-pressed="details.custom" @click="details.custom = true">
            Teks bebas
          </button>
        </div>
        <div spellcheck="false">
          <label v-if="details.custom"
            >Teks watermark<textarea
              v-model="details.text"
              autocomplete="off"
              rows="5"
              maxlength="360"
              placeholder="Ketik teks watermark…"
            />
          </label>
          <template v-else>
            <label
              >Nama file atau dokumen *<input
                v-model="details.file"
                autocomplete="off"
                required
                maxlength="140"
                placeholder="Contoh: Berita Acara.pdf"
            /></label>
            <label
              >Tanggal TTE *<input
                v-model="details.day"
                type="date"
                required
                autocomplete="off"
            /></label>
            <label
              >Diminta oleh (opsional)<input
                v-model="details.who"
                autocomplete="off"
                maxlength="80"
                placeholder="Nama peminta"
            /></label>
            <label v-if="details.who.trim()"
              >Tanggal permintaan *<input
                v-model="details.requested"
                type="date"
                required
                autocomplete="off"
            /></label>
          </template>
        </div>
        <p v-if="text" class="copy">{{ text }}</p>
      </div>
      <div class="panel">
        <h2>{{ drawing ? "Kanvas tanda tangan" : "Pratinjau" }}</h2>
        <div class="stage">
          <canvas
            v-if="drawing"
            ref="pad"
            width="1400"
            height="820"
            aria-label="Gambar tanda tangan"
            @pointerdown.prevent="stroke"
            @pointermove.prevent="stroke"
            class="drawing"
            @lostpointercapture="finish"
          />
          <canvas
            v-else-if="source"
            ref="preview"
            aria-label="Pratinjau hasil watermark"
          />
          <div v-else>
            <span>✎</span>
            <p>
              {{
                loading
                  ? "Membaca gambar…"
                  : "Pilih gambar atau buat tanda tangan langsung di sini."
              }}
            </p>
          </div>
        </div>
        <div v-if="drawing" class="row">
          <button @click="clearImage(true)">Ulangi</button>
          <button class="primary" :disabled="!ink" @click="useDrawing">
            Gunakan tanda tangan
          </button>
        </div>
        <p v-else-if="!text">
          Lengkapi kolom bertanda * atau gunakan teks bebas untuk melihat
          watermark.
        </p>
        <p v-if="error" role="alert">{{ error }}</p>
        <details v-if="source && text" open>
          <summary>Atur tampilan</summary>
          <label
            v-for="[key, name, min, max] in controls"
            :key="key"
            class="control"
            >{{ name
            }}<input
              v-model.number="style[key]"
              type="range"
              :min="min"
              :max="max"
            /><output
              >{{ style[key] }}{{ key === "angle" ? "°" : "%" }}</output
            ></label
          >
          <button @click="style = placement()">Posisi awal</button>
        </details>
        <div class="row actions">
          <button @click="reset">Batal</button>
          <select v-model="format" aria-label="Format unduhan">
            <option value="png">PNG</option>
            <option value="jpg">JPG</option>
            <option value="jpeg">JPEG</option>
          </select>
          <button
            class="primary"
            :disabled="!source || !text || saving"
            @click="download"
          >
            ↓ Unduh
          </button>
        </div>
        <p>
          {{
            format === "png"
              ? "PNG mempertahankan transparansi gambar."
              : "JPG dan JPEG memakai latar putih."
          }}
          Sisi terpanjang maksimal 2.400 piksel.
        </p>
        <p>
          Watermark hanya penanda visual. Fitur ini tidak membuat tanda tangan
          digital tersertifikasi.
        </p>
      </div>
    </div>
  </section>
</template>
<style scoped src="./watermark.css"></style>

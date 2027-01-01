<script setup>
import { ref, defineAsyncComponent } from "vue";
import { coordinates, thumbnail } from "./location.js";
const TripMap = defineAsyncComponent(() => import("./TripMap.vue"));
import PlaceSearch from "./PlaceSearch.vue";
defineProps({ items: { type: Array, required: true } });
const place = defineModel("place");
let lastName = "";
function choosePlace(row) {
  pin(row.point);
  if (!place.value || place.value === lastName) {
    lastName = Array.from(row.name).slice(0, 120).join("");
    place.value = lastName;
  }
}
const link = defineModel("link"),
  photo = defineModel("photo"),
  point = defineModel("point");
const visible = ref(false),
  busy = ref(false),
  warning = ref(""),
  panel = ref();
const format = (p) => (p ? p.lat + ", " + p.lng : "");
const text = ref(format(point.value));
function pin(p) {
  point.value = p;
  text.value = format(p);
  visible.value = true;
}
async function choose(event) {
  const file = event.target.files[0];
  if (!file) return;
  busy.value = true;
  warning.value = "";
  try {
    photo.value = await thumbnail(file);
  } catch {
    warning.value = "Gunakan JPG, PNG atau WebP hingga 10 MB.";
  } finally {
    event.target.value = "";
    busy.value = false;
  }
}
function valid() {
  if (busy.value || (text.value && !point.value)) {
    panel.value.open = true;
    panel.value.scrollIntoView({ block: "center" });
    return false;
  }
  return true;
}
defineExpose({ valid });
</script>
<template>
  <details
    ref="panel"
    :open="!!(link || photo || point)"
    @toggle="visible = $event.target.open && (visible || !!point)"
  >
    <summary>Peta, tautan &amp; foto <small> · Opsional</small></summary>
    <div class="fields">
      <label
        >Titik lokasi<input
          v-model.trim="text"
          placeholder="-6.1754, 106.8272 atau URL Maps"
          @input="
            point = coordinates($event.target.value);
            if (point) visible = true;
          "
      /></label>
      <small v-if="text && !point" role="alert"
        >Koordinat tidak terbaca. Untuk tautan pendek, gunakan kolom Tautan dan pilih titik di
        peta.</small
      >
      <div>
        <button type="button" @click="visible = !visible">
          {{ visible ? "Tutup peta" : "Pilih di peta" }}
        </button>
        <button type="button" v-if="text" @click="pin(null)">Hapus titik</button>
      </div>
      <PlaceSearch v-if="visible" :items="items" @pick="choosePlace" />
      <TripMap v-if="visible" picker :point="point" @pin="pin" />
      <label
        >Tautan<input
          type="url"
          v-model.trim="link"
          pattern="https?://.+"
          maxlength="2048"
          placeholder="https://…"
          title="Gunakan http:// atau https://"
      /></label>
      <label
        >Foto kegiatan<input
          type="file"
          accept="image/jpeg,image/png,image/webp"
          :disabled="busy"
          @change="choose"
      /></label>
      <small>{{
        busy
          ? "Memperkecil foto…"
          : "Pratinjau foto disimpan bersama itinerary. Batas 1 MiB termasuk seluruh agenda dan biaya."
      }}</small>
      <small role="alert" v-if="warning">{{ warning }}</small>
      <template v-if="photo"
        ><img :src="photo" alt="Foto kegiatan" /><button type="button" @click="photo = ''">
          Hapus foto
        </button></template
      >
    </div>
  </details>
</template>
<style scoped>
details {
  min-width: 0;
  background: #f1f7f8;
  padding: 12px;
  border-radius: 12px;
  color: #135f5c;
  font-size: 14px;
}
summary {
  cursor: pointer;
  font-weight: 700;
}
.fields,
label {
  display: grid;
  gap: 8px;
  grid-template-columns: minmax(0, 1fr);
}
.fields {
  margin-top: 12px;
}
input,
button {
  font: inherit;
  padding: 9px;
  background: white;
  border-radius: 9px;
  border: 1px solid #c3d4da;
  color: #153547;
  min-width: 0;
}
button {
  cursor: pointer;
  color: var(--teal);
  font-weight: 650;
}
img {
  max-width: 100%;
  max-height: 120px;
}
[role="alert"] {
  color: #a42b39;
}
</style>

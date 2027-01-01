<script setup>
import { computed, ref, watch } from "vue";
import { dateLabel, money, categories, stateOf, statuses } from "./agenda.js";
defineEmits(["day", "edit", "status", "done", "pay", "bill"]);
const props = defineProps({
  view: { type: Object, required: true },
  billing: Boolean,
  busy: Boolean,
  editable: Boolean,
  calendar: Boolean,
  focus: Number,
});
const position = computed(() => props.view.days.indexOf(props.view.date));
const rows = computed(() => (props.billing ? props.view.bills : props.view.items));
const expanded = ref(null);
watch(
  [() => props.view.date, () => props.billing, () => rows.value.length, () => props.focus],
  () => {
    expanded.value = props.billing ? null : props.focus;
  },
  { immediate: true, flush: "pre" },
);
function group(row) {
  return props.billing ? row.item?.date || "general" : row.date;
}
function label(day) {
  return day === "general" ? "Umum" : dateLabel(day);
}
function status(row) {
  return props.billing ? (row.paid ? "Lunas" : "Belum lunas") : statuses[stateOf(row)];
}
</script>
<template>
  <section class="daily">
    <header v-if="view.days.length">
      <div class="picker">
        <button
          aria-label="Hari sebelumnya"
          :disabled="position <= 0"
          @click="$emit('day', view.days[position - 1])"
        >
          ‹
        </button>
        <select
          aria-label="Pilih hari"
          :value="view.date"
          @change="$emit('day', $event.target.value)"
        >
          <option value="all">Semua tanggal</option>
          <option v-for="day in view.days" :key="day" :value="day">{{ label(day) }}</option>
        </select>
        <button
          aria-label="Hari berikutnya"
          :disabled="position >= view.days.length - 1"
          @click="$emit('day', view.days[position + 1])"
        >
          ›
        </button>
      </div>
      <div class="sub">
        <span v-if="billing"
          >{{ view.bills.length }} biaya · Belum dibayar
          <b>{{ money(view.cost - view.paid) }}</b></span
        >
        <span v-else>{{ view.done }} / {{ view.items.length }} selesai</span>
        <strong>{{ money(view.cost) }}</strong>
        <RouterLink
          v-if="calendar && view.date !== 'general' && view.date !== 'all'"
          :to="{ name: 'dashboard-calendar', query: { date: view.date } }"
          >Kalender ↗</RouterLink
        >
      </div>
    </header>
    <p v-if="!rows.length" class="empty">
      {{
        billing
          ? "Belum ada biaya. Pilih ＋ Biaya untuk mencatat pengeluaran."
          : "Pilih ＋ Kegiatan untuk mulai menyusun agenda."
      }}
    </p>
    <template v-for="(row, n) in rows" :key="row.index">
      <h4 v-if="view.date === 'all' && (!n || group(row) !== group(rows[n - 1]))">
        {{ label(group(row)) }}
      </h4>
      <article
        :id="(billing ? 'bill-' : 'agenda-') + (row.index + 1)"
        :class="{ bill: billing, opened: expanded === row.index }"
      >
        <button
          class="headline"
          :aria-expanded="expanded === row.index"
          @click="expanded = expanded === row.index ? null : row.index"
        >
          <time v-if="!billing">{{ row.clock || "Bebas" }}</time>
          <strong>{{ row.title }}</strong>
          <span class="amount" v-if="billing || row.cost">{{ money(row.cost) }}</span>
          <span class="badge" :class="billing ? (row.paid ? 'done' : 'due') : stateOf(row)">{{
            status(row)
          }}</span>
          <span class="caret" aria-hidden="true">›</span>
        </button>
        <div v-if="expanded === row.index" class="detail">
          <template v-if="billing">
            <p>{{ row.item?.title || "Biaya umum tanpa kegiatan" }} {{ row.item?.clock }}</p>
          </template>
          <template v-else>
            <p>
              {{
                [
                  categories[row.category][0],
                  row.minutes ? row.minutes + " menit" : "",
                  row.transport,
                  row.place,
                ]
                  .filter(Boolean)
                  .join(" · ")
              }}
            </p>
            <p v-if="row.reason">{{ statuses[row.pause] }} · {{ row.reason }}</p>
            <div v-if="row.link || row.point" class="controls links">
              <a
                v-if="row.point"
                :href="
                  'https://www.google.com/maps/search/?api=1&query=' +
                  row.point.lat +
                  ',' +
                  row.point.lng
                "
                target="_blank"
                rel="noopener noreferrer"
                >Buka Maps ↗</a
              >
              <a v-if="row.link" :href="row.link" target="_blank" rel="noopener noreferrer"
                >Buka tautan ↗</a
              >
            </div>
            <img v-if="row.photo" :src="row.photo" :alt="row.title" />
            <p v-if="row.note">{{ row.note }}</p>
            <div v-if="row.cost" class="charges">
              <div
                v-for="e in view.bills.filter((e) => e.activity === row.index + 1)"
                :key="e.index"
              >
                <span>{{ e.title }}</span><b
                  >{{ money(e.cost) }} · {{ e.paid ? "Lunas" : "Belum lunas" }}</b
                >
              </div>
            </div>
          </template>
          <div v-if="editable" class="controls">
            <template v-if="billing">
              <button
                class="primary"
                :disabled="busy || !row.cost"
                @click="$emit('pay', row.index)"
              >
                {{ row.paid ? "Batalkan lunas" : "Tandai lunas" }}
              </button>
              <button :disabled="busy" @click="$emit('bill', row.index)">Edit</button>
            </template>
            <template v-else>
              <button class="primary" :disabled="busy" @click="$emit('done', row)">
                {{ row.done ? "Batal selesai" : "Tandai selesai" }}
              </button>
              <button :disabled="busy" @click="$emit('status', row)">Status ▾</button>
              <button :disabled="busy" @click="$emit('edit', row.index)">Edit</button>
            </template>
          </div>
        </div>
      </article></template
    >
  </section>
</template>
<style scoped>
h4 {
  margin: 0;
  padding: 8px 14px;
  background: #e7f1f4;
  color: #21576b;
  font-size: 13px;
}
.detail img {
  max-width: 100%;
  max-height: 280px;
  border-radius: 12px;
  margin-bottom: 8px;
}
.detail .links {
  justify-content: flex-start;
  margin-bottom: 10px;
}
.links a {
  color: var(--teal);
  font-weight: 650;
}
.daily {
  background: white;
  border: 1px solid #dae5ec;
  border-radius: 16px;
  overflow: hidden;
  color: #163547;
  font-size: 14px;
}
header,
.sub,
.picker,
.controls,
.charges div {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
header,
.charges div {
  justify-content: space-between;
}
header {
  padding: 10px 14px;
  background: #f1f7f8;
}
.sub {
  font-size: 13px;
  color: #425970;
  gap: 6px 15px;
}
.sub strong {
  color: #163547;
  font-size: 15px;
}
.sub a {
  color: var(--teal);
  font-weight: 650;
}
button,
select {
  background: white;
  cursor: pointer;
  color: #135f5c;
  border: 1px solid #d0e0e4;
  border-radius: 9px;
  font: inherit;
  font-weight: 650;
  padding: 7px 12px;
}
button:hover:not(:disabled) {
  background: #e6f5f2;
}
button:disabled {
  opacity: 0.42;
  cursor: default;
}
.picker button {
  font-size: 22px;
  line-height: 1;
  padding: 6px 12px;
}
select {
  color: #173c52;
  padding: 7px;
}
article {
  border-top: 1px solid #e5edf2;
  scroll-margin-top: 75px;
}
.headline {
  width: 100%;
  padding: 12px 16px;
  border: none;
  border-radius: 0;
  text-align: left;
  display: flex;
  gap: 14px;
  align-items: center;
  color: #163547;
  font-size: 15px;
}
.headline strong {
  flex: 1;
  min-width: 0;
  white-space: nowrap;
  text-overflow: ellipsis;
  overflow: hidden;
}
.opened .headline strong {
  white-space: normal;
}
.opened .headline {
  background: #eaf6f4;
}
time {
  min-width: 52px;
  color: #226c70;
}
.badge {
  border-radius: 7px;
  background: #edf2fd;
  color: #375998;
  padding: 4px 9px;
  font-size: 12px;
  text-align: center;
  min-width: 88px;
}
.done {
  background: #ddf6ea;
  color: #076450;
}
.due,
.hold {
  background: #fff0d7;
  color: #935408;
}
.skip {
  background: #eeedf1;
  color: #594e6c;
}
.caret {
  font-size: 21px;
  color: #658193;
  line-height: 1;
}
.opened .caret {
  transform: rotate(90deg);
}
.amount {
  font-size: 14px;
}
.detail,
.empty {
  padding: 12px 16px;
  color: #466076;
}
.detail p {
  margin: 0 0 8px;
  white-space: pre-line;
}
.charges {
  font-size: 13px;
}
.controls {
  justify-content: flex-end;
  font-size: 13px;
}
.primary,
.primary:hover:not(:disabled) {
  background: var(--teal);
  color: white;
}
@media (max-width: 700px) {
  header {
    padding: 9px;
  }
  .picker,
  .sub {
    width: 100%;
    justify-content: space-between;
  }
  select {
    flex: 1;
    min-width: 0;
    text-align: center;
  }
  .headline {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto auto;
    gap: 4px 7px;
    padding: 10px;
    font-size: 13px;
  }
  .bill .headline {
    grid-template-columns: minmax(0, 1fr) auto auto;
  }
  .headline .amount {
    grid-column: 2;
    grid-row: 2;
    font-size: 12px;
    color: #52647c;
  }
  .bill .amount {
    grid-column: 1;
  }
  .badge {
    min-width: 0;
    padding: 3px 5px;
    font-size: 11px;
  }
  time {
    min-width: 0;
  }
  .detail {
    padding: 10px;
  }
  .controls {
    gap: 5px;
    font-size: 12px;
  }
  .controls button {
    padding: 8px;
  }
}
</style>

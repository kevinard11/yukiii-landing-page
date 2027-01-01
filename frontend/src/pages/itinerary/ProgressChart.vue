<script setup>
import { computed, ref } from "vue";
import { statuses, money } from "./agenda.js";
import { breakdown } from "./breakdown.js";
const props = defineProps({
  stats: { type: Object, required: true },
  expenses: { type: Array, required: true },
  agenda: Boolean,
});
const mode = ref(props.agenda ? "agenda" : "category");
const chart = computed(() => breakdown(props.stats, props.expenses, mode.value));
const complete = computed(() => (props.agenda ? props.stats.done : props.stats.paid));
const total = computed(() => (props.agenda ? props.stats.rows.length : props.stats.total));
const format = (n) => (props.agenda ? n : money(n));
const finished = props.agenda ? "Selesai" : "Lunas";
const pending = props.agenda ? "Terjadwal" : "Belum dibayar";
const expanded = ref(false);
function segments(count, done, hold, skip) {
  return props.agenda ? [done, count - done - hold - skip, hold, skip] : [done, count - done];
}
</script>

<template>
  <div class="panel" :class="{ agenda }">
    <div class="line">
      <h2>{{ agenda ? "Progres agenda" : "Pembayaran" }}</h2>
      <strong v-if="total">{{ Math.floor((100 * complete) / total) }}%</strong>
    </div>
    <div class="track overall" aria-hidden="true" v-if="total">
      <i
        v-for="(value, i) in segments(total, complete, stats.hold, stats.skip)"
        :key="i"
        :style="{ flex: value }"
      />
    </div>
    <div class="totals" v-if="agenda">
      <div v-for="key in ['done', 'planned', 'hold', 'skip']" :key="key">
        <span>{{ statuses[key] }}</span><b>{{ stats[key] }}</b>
      </div>
    </div>
    <div class="totals" v-else>
      <div>
        <span>Lunas</span><b>{{ money(complete) }}</b>
      </div>
      <div>
        <span>Belum dibayar</span><b>{{ money(total - complete) }}</b>
      </div>
    </div>
    <template v-if="total">
      <button class="expand" :aria-expanded="expanded" @click="expanded = !expanded">
        {{ expanded ? "Tutup rincian" : agenda ? "Rincian per hari" : "Rincian biaya" }}
        {{ expanded ? "⌃" : "⌄" }}
      </button>
      <div v-if="expanded">
        <div class="options" v-if="!agenda" role="group" aria-label="Kelompokkan biaya">
          <button
            v-for="(label, key) in { category: 'Kategori', date: 'Hari', activity: 'Kegiatan' }"
            :key="key"
            :aria-pressed="mode === key"
            @click="mode = key"
          >
            {{ label }}
          </button>
        </div>
        <p v-if="mode === 'date'">Berdasarkan tanggal kegiatan. Biaya tanpa kegiatan masuk ke Umum.</p>
        <p v-else-if="agenda">Pilih tanggal untuk melihat jam dan status setiap kegiatan.</p>
        <p v-else>Pilih batang untuk melihat rincian biaya.</p>
        <div class="groups" :key="mode">
          <details v-for="row in chart.rows" :key="row.key">
            <summary>
              <div class="line">
                <strong>{{ row.label }}</strong><b>{{
                  agenda ? row.complete + " / " + row.total : money(row.total)
                }}</b>
              </div>
              <div class="track" aria-hidden="true">
                <div :style="{ width: (100 * row.total) / chart.peak + '%' }">
                  <i
                    v-for="(value, i) in segments(row.total, row.complete, row.hold, row.skip)"
                    :key="i"
                    :style="{ flex: value }"
                  />
                </div>
              </div>
              <div v-if="agenda" class="line caption">
                <span
                  >{{ row.total - row.complete - row.skip - row.hold }} terjadwal · {{ row.hold }} ditunda ·
                  {{ row.skip }} dilewati</span
                >
              </div>
              <div v-else class="line caption">
                <span>{{ finished }} {{ format(row.complete) }}</span
                ><span>{{ pending }} {{ format(row.total - row.complete) }}</span>
              </div>
            </summary>
            <ul>
              <li class="line" v-for="(entry, i) in row.entries" :key="i">
                <span>{{ entry.name }}{{ entry.reason ? " · " + entry.reason : "" }}</span>
                <b :class="{ done: entry.complete }"
                  >{{ agenda ? statuses[entry.state] : entry.complete ? "✓ " + finished : pending
                  }}<template v-if="!agenda"> · {{ money(entry.amount) }}</template></b
                >
              </li>
            </ul>
          </details>
        </div>
      </div>
    </template>
    <p v-else>
      {{
        agenda
          ? "Tambahkan kegiatan untuk melihat progres harian."
          : "Tambahkan biaya untuk memantau pembayaran."
      }}
    </p>
  </div>
</template>

<style scoped>
.panel {
  --complete: #6551bb;
  --pending: #ed9d40;
  min-width: 0;
  padding: 16px;
  border-radius: 18px;
  background: white;
  border: 1px solid #dce6eb;
}
.agenda {
  --complete: #087f73;
  --pending: #98b4d9;
}
h2 {
  margin: 0;
  font-size: 20px;
  letter-spacing: -0.035em;
  color: #163547;
}
.totals,
.line,
.options {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 5px 10px;
}
.totals > div {
  min-width: 0;
}
.totals span,
p,
.caption {
  font-size: 13px;
  color: #52647c;
}
.totals span::before {
  content: "";
  display: inline-block;
  width: 10px;
  height: 10px;
  margin-right: 6px;
  border-radius: 3px;
  background: var(--complete);
}
.totals div + div span::before {
  background: var(--pending);
}
.totals b {
  display: block;
  font-size: clamp(18px, 1.6vw, 24px);
  letter-spacing: -0.035em;
}
.track {
  height: 10px;
  background: #edf2f8;
  overflow: hidden;
  border-radius: 5px;
  margin: 9px 0;
}
.track div,
.overall {
  height: 100%;
  display: flex;
}
.track i {
  display: block;
  height: 100%;
  background: var(--complete);
}
.overall {
  height: 16px;
  margin: 10px 0;
}
.options {
  gap: 3px;
  background: #eff2f8;
  padding: 4px;
  border-radius: 12px;
}
button {
  flex: 1;
  padding: 8px 4px;
  background: transparent;
  border: 0;
  color: #405670;
  font: inherit;
  font-size: 13px;
  font-weight: 650;
  cursor: pointer;
  border-radius: 9px;
}
button:hover,
button[aria-pressed="true"] {
  background: white;
  color: #5041a6;
  box-shadow: 0 1px 4px #172f431a;
}
.groups {
  max-height: 430px;
  overflow: auto;
}
details {
  border-top: 1px solid #e5ebf3;
}
summary {
  cursor: pointer;
  list-style: none;
  padding: 15px 4px;
  border-radius: 8px;
}
summary::-webkit-details-marker {
  display: none;
}
summary:hover,
details[open] summary {
  background: #f7fafc;
}
summary strong::before {
  content: "›";
  display: inline-block;
  font-size: 19px;
  color: var(--complete);
  margin-right: 7px;
  line-height: 1;
}
details[open] strong::before {
  transform: rotate(90deg);
}
ul {
  list-style: none;
  margin: 0;
  padding: 0 4px 12px;
}
li {
  font-size: 13px;
  padding: 8px 0;
  border-bottom: 1px dashed #dce6eb;
}
li span {
  flex: 1 1 115px;
}
li b {
  color: #55627b;
  font-weight: 550;
}
li .done {
  color: #08675f;
}

.track i:nth-child(2) {
  background: var(--pending);
}
.track i:nth-child(3),
.totals div:nth-child(3) span::before {
  background: #e59932;
}
.track i:nth-child(4),
.totals div:nth-child(4) span::before {
  background: #8b829d;
}
.expand {
  width: 100%;
  margin: 10px 0 0;
  padding: 8px;
  background: #f1f5fa;
  color: #334c64;
}
.expand[aria-expanded="true"] {
  margin-bottom: 10px;
}
@media (max-width: 520px) {
  .panel {
    padding: 10px 12px;
  }
  .totals {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .overall {
    height: 12px;
    margin: 6px 0;
  }
  .expand {
    margin-top: 6px;
    padding: 6px;
  }
  .totals b {
    font-size: 16px;
  }
  .agenda .totals b {
    display: inline;
    margin-left: 5px;
  }
  h2 {
    font-size: 17px;
  }
}
</style>

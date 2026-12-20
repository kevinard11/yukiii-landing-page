import { createSSRApp, h } from "vue";
import { renderToString } from "vue/server-renderer";
import { expect, test } from "vitest";
import PageTopology from "../src/components/PageTopology.vue";
import { isTopologyTable } from "../src/utils/pageTopology.js";

const header = ["Topologi · DEV", "Koneksi", "Tujuan"];
test("tabel biasa dan label panjang tetap dibaca sebagai tabel", () => {
  expect(isTopologyTable([["Asal", "Koneksi", "Tujuan"], ["A", "B", "C"]])).toBe(false);
  expect(isTopologyTable([header, ["A", "B", "C".repeat(40)]])).toBe(false);
});

test("diagram menggabungkan cabang dan merender label sebagai teks", async () => {
  const rows = [header, ["Go", "SQL", "PostgreSQL"], ["Go", "API", "<b>Game</b>"]];
  expect(isTopologyTable(rows)).toBe(true);
  const html = await renderToString(createSSRApp({ render: () => h(PageTopology, { rows }) }));
  expect(html.match(/role="img"/g)).toHaveLength(1);
  expect(html).toContain("&lt;b&gt;Game&lt;/b&gt;");
  expect(html).toContain("PostgreSQL");
});

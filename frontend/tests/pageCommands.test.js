import { createSSRApp, h } from "vue";
import { renderToString } from "vue/server-renderer";
import { expect, test } from "vitest";
import { isCommandTable } from "../src/utils/pageCommands.js";
import PageCommands from "../src/components/PageCommands.vue";

test("tabel biasa dan baris perintah yang tidak lengkap tetap memakai tampilan tabel", () => {
  const header = ["Terminal · VPS", "Perintah"];
  expect(isCommandTable([header])).toBe(false);
  expect(isCommandTable([["Lokasi", "Perintah"], ["Laptop", "make release"]])).toBe(false);
  expect(isCommandTable([header, ["Cek", ""]])).toBe(false);
  expect(isCommandTable([header, ["Cek", "make vps-ps\nmake vps-down"]])).toBe(false);
});

test.each(["Laptop", "VPS"])("kartu %s memisahkan judul, tombol dan teks perintah", async location => {
  const rows = [["Terminal · " + location, "Perintah"], ["Uji", "echo '<contoh>'"]];
  expect(isCommandTable(rows)).toBe(true);
  const html = await renderToString(createSSRApp({ render: () => h(PageCommands, { rows }) }));
  expect(html).toContain("Terminal · " + location);
  expect(html).toContain("Salin perintah Uji");
  expect(html).toContain("&lt;contoh&gt;");
});

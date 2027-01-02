import { dateColor } from "./dateColor.js";
import { guestLines } from "./guests.js";
import { unzipSync, zipSync, strFromU8, strToU8 } from "fflate";
import { fresh, values, scheduleDays, dateText, separateDate } from "./model.js";
const ns = "http://schemas.openxmlformats.org/wordprocessingml/2006/main";
const all = (el, name) => Array.from(el.getElementsByTagNameNS(ns, name));
const text = (el) =>
  all(el, "t")
    .map((t) => t.textContent)
    .join("");
const cells = (row) => all(row, "tc");
const cellText = (cell) => all(cell, "p").map(text).join(" ").trim();
const rows = (t) => all(t, "tr").map((r) => cells(r).map(cellText));
const parse = (b) => new DOMParser().parseFromString(strFromU8(b), "application/xml");
const main = "word/document.xml";
const token = /\{\{?([\p{L}_][\p{L}\d_ .-]{0,60})\}\}?/gu;
function wordDate(s, fallback) {
  const match = s.toLowerCase().match(/(\d{1,2})\s+([a-z]+)\s+(\d{4})/);
  if (!match) return fallback;
  const month =
    "januari februari maret april mei juni juli agustus september oktober november desember"
      .split(" ")
      .indexOf(match[2]) + 1;
  return month
    ? [match[3], String(month).padStart(2, "0"), match[1].padStart(2, "0")].join("-")
    : fallback;
}
export async function template(id) {
  const res = await fetch("/api/documents/templates/" + id + "/file", { cache: "no-store" });
  if (!res.ok) throw Error("Template tidak tersedia.");
  const files = unzipSync(new Uint8Array(await res.arrayBuffer()));
  const xml = parse(files[main]),
    body = all(xml, "body")[0];
  if (!body) throw Error("Struktur Word tidak dikenali.");
  const b = [...body.children];
  const invitation =
    !id ||
    (b.length === 71 &&
      b[68].localName === "tbl" &&
      text(b[0]).includes("KOMUNIKASI DAN DIGITAL") &&
      text(b[29]).includes("Daftar Pejabat"));
  if (invitation) {
    const image = files["word/media/image1.png"];
    return {
      files,
      invitation,
      logo: image ? URL.createObjectURL(new Blob([image], { type: "image/png" })) : "",
      seed(kind) {
        const d = fresh(kind);
        if (id) {
          Object.assign(d.fields, {
            opening: text(b[9]),
            event: text(b[14]).split(":").slice(1).join(":").trim(),
            signer: text(b[23]),
            place: text(b[13]).split(":").pop(),
            time: text(b[12])
              .replace(/^[^:]*:/, "")
              .trim(),
            position: text(b[19]).replace(/,$/, ""),
            date: wordDate(text(b[3]), d.fields.date),
            day: wordDate(text(b[11]), d.fields.day),
          });
          d.internal = b.slice(31, 50).map((p) => [text(p)]);
          d.external = [[text(b[52])]];
          d.agenda = rows(b[68]).slice(2);
          d.sign = rows(b[21]).slice(1);
        }
        return d;
      },
    };
  }
  // Untuk Word biasa, pertahankan paragraf tanpa perubahan. Token dengan nama sama berbagi satu nilai.
  const nodes = all(body, "p");
  const paragraphs = nodes.map(text);
  const keys = [...new Set(paragraphs.flatMap((s) => Array.from(s.matchAll(token), (m) => m[1])))];
  const parts = paragraphs.map((s, i) =>
    keys.length ? s.split(token) : s.trim() ? ["", "p" + i, ""] : [s],
  );
  const fields = keys.length
    ? keys.map((k) => ["custom_" + k, k, ""])
    : paragraphs.flatMap((s, i) => (s.trim() ? [["custom_p" + i, "Paragraf " + (i + 1), s]] : []));
  if (!fields.length || fields.length > 300)
    throw Error(
      "Gunakan 1–300 bidang teks. Tandai bagian yang dapat diedit dengan {{nama_field}}.",
    );
  const lookup = new Map(nodes.map((p, i) => [p, parts[i]]));
  const blocks = b.flatMap((node) => {
    if (node.localName === "tbl")
      return [
        {
          rows: all(node, "tr").map((r) =>
            cells(r).map((c) => all(c, "p").map((p) => lookup.get(p))),
          ),
        },
      ];
    if (node.localName === "p") return [{ parts: lookup.get(node) }];
    return all(node, "p").map((p) => ({ parts: lookup.get(p) }));
  });
  return {
    files,
    blocks,
    parts,
    fields,
    seed(kind) {
      const d = fresh(kind);
      d.fields = { event: "", ...Object.fromEntries(fields.map(([k, , s]) => [k, s])) };
      return d;
    },
  };
}
function element(parent, name, val) {
  const el = parent.ownerDocument.createElementNS(ns, "w:" + name);
  if (val != null) el.setAttributeNS(ns, "w:val", val);
  parent.append(el);
  return el;
}
function set(p, s, style = {}) {
  const runs = typeof s === "string" ? [[s, style]] : s;
  style = runs.find(([, fmt]) => fmt?.align)?.[1] || {};
  const old = all(p, "r")[0]?.getElementsByTagNameNS(ns, "rPr")[0]?.cloneNode(true);
  let pr = all(p, "pPr")[0];
  p.replaceChildren();
  if (pr) p.append(pr);
  else pr = element(p, "pPr");
  if (style.align) {
    all(pr, "jc").forEach((x) => x.remove());
    element(pr, "jc", style.align);
  }
  for (const [value, format] of runs) {
    if (!value) continue;
    const style = format || {};
    const run = element(p, "r");
    const fmt = old?.cloneNode(true) || element(run, "rPr");
    if (old) run.append(fmt);
    for (const k of ["b", "i", "u"])
      if (style[k] !== undefined) {
        all(fmt, k).forEach((x) => x.remove());
        element(fmt, k, k === "u" ? (style[k] ? "single" : "none") : Number(style[k]));
      }
    for (const chunk of value.split(/([\n\t])/)) {
      if (chunk === "\n") element(run, "br");
      else if (chunk === "\t") element(run, "tab");
      else if (chunk) {
        const t = element(run, "t");
        t.setAttributeNS("http://www.w3.org/XML/1998/namespace", "xml:space", "preserve");
        t.textContent = chunk;
      }
    }
  }
}
function setDateRow(tr, day) {
  const dateCell = cells(tr)[0];
  const { backgroundColor, color } = dateColor(day.dateInk);
  const props = all(dateCell, "tcPr")[0] || element(dateCell, "tcPr");
  const shading = all(props, "shd")[0] || element(props, "shd", "clear");
  shading.removeAttributeNS(ns, "themeFill");
  shading.setAttributeNS(ns, "w:fill", backgroundColor.slice(1));
  const dateParagraph = all(dateCell, "p")[0];
  set(dateParagraph, dateText(day.fields.day, true));
  for (const run of all(dateParagraph, "rPr")) {
    all(run, "color").forEach((node) => node.remove());
    element(run, "color", color.slice(1));
  }
}
function appendRows(node, templateRow, data) {
  for (const row of data) {
    const tr = templateRow.cloneNode(true);
    all(tr, "trHeight").forEach((h) => h.remove());
    cells(tr).forEach((cell, i) => {
      const [p, ...extra] = all(cell, "p");
      extra.forEach((x) => x.remove());
      set(p, row[i] || "");
    });
    node.append(tr);
  }
}
function table(node, skip, data) {
  const original = all(node, "tr").slice(skip);
  appendRows(node, original[0], data);
  original.forEach((x) => x.remove());
}
function invitation(body, d) {
  // Indeks mengikuti elemen langsung pada tiga section template TOK PKI.
  const b = [...body.children],
    f = values(d);
  const field = (k) => [f[k], d.styles[k]];
  const put = (i, k, prefix = "", suffix = "") => set(b[i], [[prefix], field(k), [suffix]]);
  const stacked = separateDate(d);
  const stamp = [field("city"), [", "], field("date")];
  const number = [["Nomor\t: "], field("number")];
  // Paragraf sebelumnya masih ditempati garis kop. Sisipkan baris khusus untuk tanggal.
  const dateLine = stacked ? b[3].cloneNode(true) : b[3];
  if (stacked) {
    b[3].before(dateLine);
    set(dateLine, [["\t\t"], ...stamp]);
    set(b[3], number);
  } else {
    set(b[3], [...number, ["\t"], ...stamp]);
  }
  const tabs = all(dateLine, "tabs")[0];
  const last = all(tabs, "tab").at(-1);
  last.setAttributeNS(ns, "w:val", "right");
  last.setAttributeNS(ns, "w:pos", "9900");
  put(4, "nature", "Sifat\t: ");
  set(b[5], [["Lampiran\t: "], field("attachment"), ["\nHal\t: "], field("subject")]);
  all(b[5], "ind").forEach((x) => x.setAttributeNS(ns, "w:right", "0"));
  set(b[7], [["Kepada Yth. "], field("recipient"), ["\ndi "], field("address")]);
  all(b[7], "ind").forEach((x) => x.setAttributeNS(ns, "w:right", "0"));
  put(9, "opening");
  for (const [i, k, label] of [
    [11, "day", "Hari, tanggal"],
    [12, "time", "Waktu"],
    [13, "place", "Tempat"],
    [14, "event", "Acara"],
  ])
    put(i, k, label + "\t:\t");
  put(16, "closing");
  for (const [pos, tbl, name, on, data] of [
    [19, 21, 23, d.showSign, d.sign],
    [56, 59, 60, d.showSecond, d.shared ? d.sign : d.second],
  ]) {
    put(pos, "position", "", ",");
    put(name, "signer");
    if (on && data.length) table(b[tbl], 1, data);
    else b[tbl].remove();
    set(b[pos + 1], "\n".repeat(Math.max(0, Math.min(8, d.space) - 1)));
  }
  for (const i of [25, 62]) {
    if (stacked && i === (d.guests ? 25 : 62)) {
      // Geser ketiga judul dan tab titik dua bersama-sama satu tab Word (720 twip).
      for (const paragraph of b.slice(i, i + 3)) {
        const props = all(paragraph, "pPr")[0];
        all(props, "ind")[0].setAttributeNS(ns, "w:left", "3960");
        for (const tab of all(props, "tab")) tab.setAttributeNS(ns, "w:pos", "5314");
      }
    }
    put(i, "subject", "Lampiran " + (i === 25 || !d.guests ? "I" : "II") + " : ");
    put(i + 1, "number", "Nomor\t: ");
    put(i + 2, "date", "Tanggal\t: ");
  }
  // Baris hasil clone berada di luar daftar elemen asli yang dihapus di bawah.
  if (d.guests)
    for (const [from, end, recipients] of [
      [31, 49, d.internal],
      [52, 52, d.external],
    ]) {
      const list = guestLines(recipients);
      if (!list.length) b[from - 1].remove();
      for (const value of list) {
        const p = b[from].cloneNode(true);
        set(p, value);
        b[from].before(p);
      }
      b.slice(from, end + 1).forEach((p) => p.remove());
    }
  if (d.schedule) {
    const [, heading, ...original] = all(b[68], "tr");
    for (const day of scheduleDays(d)) {
      const tr = heading.cloneNode(true);
      setDateRow(tr, day);
      b[68].append(tr);
      appendRows(b[68], original[0], day.agenda);
    }
    heading.remove();
    original.forEach((row) => row.remove());
  }
  // Pindahkan section terakhir bila lampiran dimatikan supaya tidak mencetak halaman kosong.
  const sections = [all(b[24], "sectPr")[0], all(b[61], "sectPr")[0], b[70]];
  for (const sec of sections)
    for (const t of all(sec, "type")) t.setAttributeNS(ns, "w:val", "nextPage");
  if (!d.schedule) {
    b.slice(62, 70).forEach((p) => p.remove());
    b[70].replaceWith(sections[d.guests ? 1 : 0].cloneNode(true));
    b[61].remove();
  }
  if (!d.guests) b.slice(25, 62).forEach((p) => p.remove());
  if (!d.schedule && !d.guests) b[24].remove();
}
export function exportWord(t, d) {
  const xml = parse(t.files[main]),
    body = all(xml, "body")[0];
  if (t.invitation) invitation(body, d);
  else
    all(body, "p").forEach((p, i) => {
      const parts = t.parts[i];
      if (parts.length < 2) return;
      const runs = parts.map((x, j) =>
        j % 2 ? [d.fields["custom_" + x], d.styles["custom_" + x]] : [x],
      );
      if (runs.some(([, fmt]) => fmt) || runs.map(([s]) => s).join("") !== text(p)) set(p, runs);
    });
  return zipSync(
    { ...t.files, [main]: strToU8(new XMLSerializer().serializeToString(xml)) },
    { level: 4 },
  );
}

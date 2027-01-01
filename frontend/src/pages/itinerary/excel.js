import writeXlsxFile from "write-excel-file/browser";
import { statuses, stateOf, categories, fileName } from "./agenda.js";

function sheet(name, headers, widths, rows) {
  return {
    sheet: name,
    columns: widths.map((width) => ({ width })),
    data: [
      headers.map((value) => ({ value, fontWeight: "bold", color: "#ffffff", backgroundColor: "#08675f" })),
      ...rows.map((row) =>
        row.map((value) =>
          typeof value === "number"
            ? { value, type: Number, format: "#,##0" }
            : { value: value || "", type: String, wrap: true },
        ),
      ),
    ],
  };
}
export function download(plan, stats, createdAt) {
  return writeXlsxFile([
    sheet(
      "Ringkasan",
      ["Itinerary", plan.title],
      [28, 44],
      [
        ["Lokasi", plan.destination],
        ["Mulai", plan.start],
        ["Selesai", plan.end],
        ["Agenda selesai", stats.done + " / " + stats.rows.length],
        ["Ditunda", stats.hold],
        ["Dilewati", stats.skip],
        ["Terjadwal", stats.planned],
        ["Anggaran (Rp)", plan.budget || "Belum diatur"],
        ["Total (Rp)", stats.total],
        ["Lunas (Rp)", stats.paid],
        ["Belum dibayar (Rp)", stats.total - stats.paid],
        ["Sisa (Rp)", plan.budget ? plan.budget - stats.total : "—"],
        ...Object.entries(stats.costs).map(([key, value]) => [categories[key][0], value]),
      ],
    ),
    sheet(
      "Agenda",
      [
        "Tanggal",
        "Jam",
        "Menit",
        "Kegiatan",
        "Kategori",
        "Lokasi",
        "Transportasi",
        "Status",
        "Alasan",
        "Biaya (Rp)",
        "Catatan",
      ],
      [16, 10, 10, 36, 19, 25, 20, 16, 36, 18, 50],
      stats.rows.map((i) => [
        i.date,
        i.clock,
        i.minutes || "",
        i.title,
        categories[i.category][0],
        i.place,
        i.transport,
        statuses[stateOf(i)],
        i.reason,
        i.cost,
        i.note,
      ]),
    ),
    sheet(
      "Biaya",
      ["Rincian", "Kegiatan", "Biaya (Rp)", "Pembayaran"],
      [34, 36, 19, 20],
      plan.expenses.map((e) => [
        e.title,
        plan.items[e.activity - 1]?.title || "Umum",
        e.cost,
        e.paid ? "Lunas" : "Belum dibayar",
      ]),
    ),
  ]).toFile(fileName(plan.title, createdAt));
}

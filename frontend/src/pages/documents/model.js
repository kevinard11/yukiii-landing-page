export const labels = {
  event: "Nama acara",
  city: "Kota surat",
  date: "Tanggal surat",
  number: "Nomor surat",
  nature: "Sifat",
  attachment: "Lampiran",
  subject: "Hal",
  recipient: "Kepada Yth.",
  address: "Lokasi penerima",
  opening: "Pembuka",
  day: "Tanggal kegiatan",
  time: "Waktu",
  place: "Tempat",
  closing: "Penutup",
  position: "Jabatan",
  signer: "Penandatangan",
};
export const lists = {
  internal: ["Internal", "Nama atau jabatan"],
  external: ["Eksternal", "Nama atau instansi"],
  agenda: ["Susunan kegiatan", "Waktu", "Kegiatan", "Keterangan"],
  sign: ["Paraf surat", "Nama jabatan", "Paraf"],
  second: ["Paraf lampiran", "Nama jabatan", "Paraf"],
};
export function today(d = new Date()) {
  return [
    d.getFullYear(),
    String(d.getMonth() + 1).padStart(2, "0"),
    String(d.getDate()).padStart(2, "0"),
  ].join("-");
}
export function dateText(value, weekday = false) {
  if (!value) return "";
  const d = new Date(value + "T12:00:00");
  return Number.isNaN(+d)
    ? ""
    : d.toLocaleDateString("id-ID", {
        weekday: weekday ? "long" : undefined,
        day: "numeric",
        month: "long",
        year: "numeric",
      });
}
export function filename(kind, date, event) {
  const safe = (s) =>
    Array.from(
      s
        .trim()
        .replace(/[^\p{L}\p{N}_-]+/gu, "-")
        .replace(/^-+|-+$/g, ""),
    )
      .slice(0, 80)
      .join("") || "dokumen";
  return ["draft", safe(kind.toLowerCase()), date.replaceAll("-", ""), safe(event)].join("-");
}
export function fresh(kind) {
  return {
    kind,
    created: today(),
    styles: {},
    fields: {
      event: "",
      city: "Jakarta",
      date: today(),
      number: "",
      nature: "Biasa",
      attachment: "",
      subject: "Undangan",
      recipient: "(daftar terlampir)",
      address: "Tempat",
      opening:
        "Dengan hormat, kami mengundang Bapak/Ibu untuk hadir dalam kegiatan yang akan dilaksanakan pada",
      day: today(),
      time: "10.00 WIB s.d. selesai",
      place: "",
      closing:
        "Demikian undangan ini kami sampaikan. Atas perhatian dan kerja sama Bapak/Ibu, kami ucapkan terima kasih.",
      position: "Direktur Infrastruktur Pemerintah Digital",
      signer: "",
    },
    internal: [[""]],
    external: [],
    agenda: [
      ["10.00 – 10.10", "Pembukaan dan arahan", ""],
      ["10.10 – 11.30", "Pemaparan materi", ""],
      ["11.30 – 12.00", "Diskusi dan tanya jawab", ""],
      ["12.00", "Penutup", ""],
    ],
    sign: [["Plt. Kepala Balai Layanan PDN", ""]],
    second: [],
    shared: true,
    showSign: true,
    showSecond: true,
    guests: true,
    schedule: true,
    space: 3,
  };
}
// Hari pertama tetap memakai struktur draft lama dan tanggal pada surat.
export function scheduleDays(d) {
  return [d, ...(d.extraDays || [])];
}
export function shiftDay(day, delta = 1) {
  const date = new Date(day + "T12:00:00");
  date.setDate(date.getDate() + delta);
  return today(date);
}
export function addDay(d) {
  const last = scheduleDays(d).at(-1);
  (d.extraDays ??= []).push({
    fields: { day: shiftDay(last.fields.day) },
    dateInk: last.dateInk?.slice(),
    agenda: [["", "", ""]],
  });
}
export function removeDay(d, index) {
  if (!d.extraDays?.length) return;
  if (index) d.extraDays.splice(index - 1, 1);
  else {
    const first = d.extraDays.shift();
    d.fields.day = first.fields.day;
    d.dateInk = first.dateInk;
    d.agenda = first.agenda;
  }
}
function letterDay(d) {
  const dates = scheduleDays(d).map((day) => day.fields.day);
  const consecutive =
    dates.length > 1 && dates.every((date, i) => i === 0 || date === shiftDay(dates[i - 1]));
  if (consecutive) return dateText(dates[0], true) + " s.d. " + dateText(dates.at(-1), true);
  return dates.map((date) => dateText(date, true)).join("; ");
}
export function values(d) {
  const f = d.fields;
  return {
    ...f,
    date: dateText(f.date),
    day: f.dayText?.trim() || letterDay(d),
    attachment:
      f.attachment ||
      ["–", "1 (satu) berkas", "2 (dua) berkas"][Number(d.guests) + Number(d.schedule)],
  };
}

// Judul draft mengikuti nama acara. Tanggal surat dan kegiatan tetap mengikuti isi sumber.
export function duplicateDraft({ templateId, state }, title) {
  const copy = structuredClone(state);
  copy.created = today();
  copy.fields.event = title;
  return { templateId, title, state: copy };
}

// Ruang antara tab nomor dan batas kanan di Word, dikurangi spasi pemisah.
const headerWidth = (9900 - 2433) / 20 - 20;
let ruler;
export function separateDate(d, measure = textWidth) {
  const { number, city, date } = d.fields;
  if (!number) return false;
  return (
    /[\r\n]/.test(number) ||
    measure(number, d.styles.number) + measure(city + ", " + dateText(date), d.styles.city) > headerWidth
  );
}

function textWidth(text, style) {
  ruler ??= document.createElement("canvas").getContext("2d");
  ruler.font = (style?.b ? "bold " : "") + "12px Arial, sans-serif";
  return ruler.measureText(text).width;
}

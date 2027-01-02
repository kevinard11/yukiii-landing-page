import { expect, it } from "vitest";
import {
  filename,
  values,
  fresh,
  duplicateDraft,
  today,
  addDay,
  removeDay,
  scheduleDays,
  separateDate,
} from "../src/pages/documents/model.js";
import { mayOpenRoute, menuLabels } from "../src/router/privateNavigation.js";
it("menjaga nama file sesuai tanggal pembuatan dan membersihkan pemisah path", () => {
  expect(filename("Undangan", "2026-11-01", "TOK / PKI")).toBe("draft-undangan-20261101-TOK-PKI");
  expect(filename("Nota Dinas", "2027-03-10", "Rapat")).toBe("draft-nota-dinas-20270310-Rapat");
});
it("menghitung hari dan lampiran tanpa menimpa isian manual", () => {
  const d = fresh("Undangan");
  d.fields.day = "2026-12-30";
  expect(values(d).day).toBe("Rabu, 30 Desember 2026");
  expect(values(d).attachment).toMatch(/^2/);
  d.guests = false;
  expect(values(d).attachment).toMatch(/^1/);
  d.schedule = false;
  expect(values(d).attachment).toBe("–");
  d.fields.attachment = "3 lembar";
  expect(values(d).attachment).toBe("3 lembar");
});
it("membatasi menu Draft Dokumen sesuai izin", () => {
  expect(menuLabels.documents).toBe("Draft Dokumen");
  expect(mayOpenRoute("dashboard-documents", () => false)).toBe(false);
});

import { guestNames, appendGuests, guestLines } from "../src/pages/documents/guests.js";
it("menambahkan daftar tempel tanpa mengubah gelar atau menghapus penerima lama", () => {
  const names = guestNames(" Ana, S.T.\r\n\n Budi ");
  expect(appendGuests([["Lama"], [""]], names)).toEqual([["Lama"], ["Ana, S.T."], ["Budi"]]);
});
it("membaca kolom Nama dari CSV dan menjaga kutipan", () => {
  expect(guestNames('\uFEFFInstansi;Nama\r\nUnit;"A ""Adi"", S.T."\nUnit;B', true)).toEqual([
    'A "Adi", S.T.',
    "B",
  ]);
  expect(guestNames('No,Nama\n1,"A, B"', true)).toEqual(["A, B"]);
  expect(guestNames("Satu\nDua", true)).toEqual(["Satu", "Dua"]);
  expect(() => guestNames('Nama\n"rusak', true)).toThrow();
});
it("menghapus nomor urut tanpa mengubah inisial, gelar, dan angka di tengah nama", () => {
  const input = "1.Direktur;\n2. M. Contoh, Unit 2;\r\n3) Adi, S.T.;;\n(4) Budi\n5. ;";
  const names = guestNames(input);
  expect(names).toEqual(["Direktur", "M. Contoh, Unit 2", "Adi, S.T.", "Budi"]);
  expect(guestLines(appendGuests([], names))).toEqual([
    "Direktur;",
    "M. Contoh, Unit 2;",
    "Adi, S.T.;",
    "Budi;",
  ]);
  expect(guestLines([[""], ["1.Direktur;;"], ["Nama"]])).toEqual(["Direktur;", "Nama;"]);
});
it("membersihkan nomor dan titik koma setelah membaca kolom nama CSV", () => {
  expect(guestNames('No,Nama\n1,"1.Adi, S.T.;"\n2,2.Budi;', true)).toEqual(["Adi, S.T.", "Budi"]);
});
import { dateColor, inkFromHex } from "../src/pages/documents/dateColor.js";
it("memakai biru template di draft lama dan menyesuaikan kontras untuk CMYK", () => {
  expect(dateColor()).toEqual({ backgroundColor: "#00AFEF", color: "#000000" });
  expect(dateColor([0, 0, 0, 100])).toEqual({ backgroundColor: "#000000", color: "#FFFFFF" });
  expect(dateColor([0, 100, 100, 0]).backgroundColor).toBe("#FF0000");
  expect(dateColor([200])).toEqual(dateColor());
});
it("menyinkronkan HEX enam digit dengan CMYK tanpa mengubah warna", () => {
  for (const hex of ["#00AFEF", "#000000", "#FFFFFF", "#010203", "#DF548A"]) {
    expect(dateColor(inkFromHex(hex)).backgroundColor).toBe(hex);
  }
  expect(inkFromHex(" 00afef ")).toEqual(inkFromHex("#00AFEF"));
  for (const code of ["#12345", "#00AFEG", "#000000FF", ""]) expect(inkFromHex(code)).toBeNull();
});

it("menduplikasi isi dan template tanpa membawa identitas atau mengubah draft asal", () => {
  const state = fresh("Undangan");
  state.created = "2020-01-01";
  state.fields.event = "Rapat awal";
  state.fields.day = "2030-02-03";
  state.internal = [["Peserta"]];
  state.dateInk = [0, 12, 15, 0];
  const copy = duplicateDraft({ id: 7, revision: 3, templateId: 2, state }, "Rapat baru");
  expect(copy).toEqual({
    templateId: 2,
    title: "Rapat baru",
    state: { ...state, created: today(), fields: { ...state.fields, event: "Rapat baru" } },
  });
  copy.state.internal[0][0] = "Nama lain";
  expect(state.internal[0][0]).toBe("Peserta");
  expect(state.fields.event).toBe("Rapat awal");
  expect(state.created).toBe("2020-01-01");
});

it("mempertahankan draft lama dan memisahkan jadwal serta warna tiap hari", () => {
  const d = fresh("Undangan");
  d.fields.day = "2026-12-31";
  d.dateInk = [100, 0, 0, 0];
  expect(scheduleDays(d)).toHaveLength(1);
  addDay(d);
  const second = d.extraDays[0];
  expect(second.fields.day).toBe("2027-01-01");
  expect(second.dateInk).toEqual(d.dateInk);
  second.dateInk[0] = 20;
  second.agenda[0][1] = "Diskusi";
  expect(d.agenda[0][1]).not.toBe("Diskusi");
  expect(d.dateInk[0]).toBe(100);
  second.fields.day = "2027-01-04";
  expect(values(d).day).toBe("Kamis, 31 Desember 2026; Senin, 4 Januari 2027");
  addDay(d);
  removeDay(d, 2);
  removeDay(d, 0);
  expect(values(d).day).toBe("Senin, 4 Januari 2027");
  expect(d.agenda[0][1]).toBe("Diskusi");
  expect(d.dateInk[0]).toBe(20);
  removeDay(d, 0);
  expect(scheduleDays(d)).toHaveLength(1);
});

it("meringkas hanya tanggal berurutan dan memisahkan teks surat dari lampiran", () => {
  const d = fresh("Undangan");
  d.fields.day = "2027-01-02";
  addDay(d);
  addDay(d);
  expect(values(d).day).toBe("Sabtu, 2 Januari 2027 s.d. Senin, 4 Januari 2027");
  d.fields.dayText = "Sesuai jadwal terlampir";
  expect(values(d).day).toBe("Sesuai jadwal terlampir");
  expect(scheduleDays(d).map((x) => x.fields.day)).toEqual([
    "2027-01-02",
    "2027-01-03",
    "2027-01-04",
  ]);
  d.fields.dayText = " ";
  d.extraDays[1].fields.day = "2027-01-05";
  expect(values(d).day).toBe(
    "Sabtu, 2 Januari 2027; Minggu, 3 Januari 2027; Selasa, 5 Januari 2027",
  );
  const year = fresh("Undangan");
  year.fields.day = "2026-12-31";
  addDay(year);
  expect(values(year).day).toBe("Kamis, 31 Desember 2026 s.d. Jumat, 1 Januari 2027");
});

it("memisahkan tanggal bila lebar nomor dan tanggal melebihi ruang satu baris", () => {
  const d = fresh("Undangan");
  d.fields.date = "2027-01-02";
  const measure = (text) => text.length * 6;
  d.fields.number = "123/X";
  expect(separateDate(d, measure)).toBe(false);
  d.fields.number = "B-12345/DJTPD/DIPD/UNDANGAN/KEGIATAN/09/2027";
  expect(separateDate(d, measure)).toBe(true);
  d.fields.number = "123/X";
  expect(separateDate(d, measure)).toBe(false);
});

import { expect, it } from "vitest";
import { message } from "../src/pages/watermark/watermark.js";

const base = {
  file: "Berita Acara.pdf",
  day: "2027-01-01",
  who: "",
  requested: "",
};
it("template hanya menampilkan identitas peminta bersama tanggal permintaan", () => {
  expect(message(base)).toBe(
    "This signature is valid only for Berita Acara.pdf on 1 Jan 2027.",
  );
  expect(message({ ...base, who: "HR" })).toBe("");
  expect(message({ ...base, who: "HR", requested: "2026-12-31" })).toContain(
    "Based on request from HR on 31 Dec 2026.",
  );
  expect(message({ ...base, who: " ", requested: "2026-12-31" })).toBe(
    message(base),
  );
});
it("mewajibkan dokumen dan tanggal hanya pada template", () => {
  expect(message({ ...base, file: " " })).toBe("");
  expect(message({ ...base, day: "" })).toBe("");
  expect(message({ custom: true, text: " Bebas " })).toBe("Bebas");
});

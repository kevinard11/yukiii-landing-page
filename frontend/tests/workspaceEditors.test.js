import { it, expect } from "vitest";
import { makeEditorBlock, serializeBlocks } from "../src/utils/pageBlocks.js";
import { groupByStatus, subtaskProgress } from "../src/utils/todoBoard.js";
import { toDateInput, dateTimeForAPI, linksForAPI } from "../src/utils/todoForm.js";

it("menjaga tabel, urutan blok dan ID gambar tanpa memasukkan file lokal", () => {
  const rows = [["A", "B"], [" 1 "]];
  const table = makeEditorBlock({ type: "table", data: { rows } }, 1);
  const image = makeEditorBlock({ type: "image", data: { image_id: 3 } }, 2);
  expect(serializeBlocks([table, { ...image, pendingFile: {} }, image])).toEqual([
    { type: "table", data: { rows: [["A", "B"], ["1", ""]] } },
    { type: "image", data: { image_id: 3, alt_text: "" } },
  ]);
  expect(rows[1]).toEqual([" 1 "]);
});

it("progres menghitung semua subtask walau hanya sebagian tampak di board", () => {
  const tasks = ["todo", "done", "todo"].map((status, i) => ({ todo_id: i + 2, parent_todo_id: 1, status }));
  expect(subtaskProgress(tasks).get(1)).toEqual({ done: 1, total: 3 });
  const board = groupByStatus([tasks[0], tasks[2]]);
  expect(board.find(c => c.status === "todo").items).toEqual([tasks[0], tasks[2]]);
  expect(board.find(c => c.status === "done").items).toEqual([]);
});

it("mempertahankan hari lokal dan urutan relasi saat menyimpan task", () => {
  expect(toDateInput(dateTimeForAPI("2026-01-01", true))).toBe("2026-01-01");
  expect(linksForAPI({ pageIDs: ["7"], linksText: "  https://example.org\n " })).toEqual([
    { type: "page", page_id: 7 }, { type: "url", url: "https://example.org" },
  ]);
});

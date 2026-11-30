import { test } from "node:test";
import assert from "node:assert/strict";
import { isTodoVisibleOnBoard } from "../src/utils/todoVisibility.js";

// Batas diukur tepat 24 jam sejak task atau subtask selesai.
test("task selesai lama disembunyikan sampai riwayat ditampilkan", () => {
  const now = Date.parse("2026-11-30T12:00:00Z");
  assert.equal(isTodoVisibleOnBoard({ status: "done", completed_at: "2026-11-29T12:00:01Z" }, false, now), true);
  assert.equal(isTodoVisibleOnBoard({ status: "done", completed_at: "2026-11-29T12:00:00Z" }, false, now), false);
  assert.equal(isTodoVisibleOnBoard({ status: "done", completed_at: "2026-11-28T12:00:00Z", parent_todo_id: 1 }, true, now), true);
});

// Data tanpa timestamp yang valid dan task yang belum selesai tetap bisa ditemukan.
test("task aktif dan timestamp yang hilang tetap terlihat", () => {
  const now = Date.parse("2026-11-30T12:00:00Z");
  assert.equal(isTodoVisibleOnBoard({ status: "in_progress", completed_at: "2026-11-20T12:00:00Z" }, false, now), true);
  assert.equal(isTodoVisibleOnBoard({ status: "done", completed_at: null }, false, now), true);
  assert.equal(isTodoVisibleOnBoard({ status: "done", completed_at: "tidak-valid" }, false, now), true);
});

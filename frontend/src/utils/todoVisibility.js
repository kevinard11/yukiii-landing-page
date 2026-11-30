// Task selesai disembunyikan setelah tepat 24 jam; tanggal tidak valid tetap terlihat agar tidak hilang.
export function isTodoVisibleOnBoard(todo, showAllDone, now) {
  if (todo.status !== "done" || showAllDone || !todo.completed_at) return true;
  const completedAt = Date.parse(todo.completed_at);
  if (Number.isNaN(completedAt)) return true;
  return now - completedAt < 24 * 60 * 60 * 1000;
}

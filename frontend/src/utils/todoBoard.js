export const columns = [
  { status: "todo", title: "To do", hint: "Belum dikerjakan", color: "slate" },
  { status: "in_progress", title: "In progress", hint: "Sedang dikerjakan", color: "blue" },
  { status: "blocked", title: "Blocked", hint: "Menunggu atau terhambat", color: "amber" },
  { status: "done", title: "Done", hint: "Sudah selesai", color: "green" },
];

export const priorities = [
  { value: "low", label: "Rendah" },
  { value: "medium", label: "Normal" },
  { value: "high", label: "Tinggi" },
  { value: "urgent", label: "Mendesak" },
];

// Data induk dan progres tetap mencakup subtask yang disembunyikan filter.
export function subtaskProgress(todos) {
  const progress = new Map();
  for (const todo of todos) {
    if (!todo.parent_todo_id) continue;
    const count = progress.get(todo.parent_todo_id) || { done: 0, total: 0 };
    count.total++;
    if (todo.status === "done") count.done++;
    progress.set(todo.parent_todo_id, count);
  }
  return progress;
}

export function groupByStatus(todos) {
  const groups = new Map(columns.map(({ status }) => [status, []]));
  for (const todo of todos) groups.get(todo.status)?.push(todo);
  return columns.map(column => ({ ...column, items: groups.get(column.status) }));
}

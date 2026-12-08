const clock = new Intl.DateTimeFormat("id-ID", { hour: "2-digit", minute: "2-digit", hourCycle: "h23" });

export function calendarItemTime(item) {
  if (item.all_day) return "Seharian";
  const start = clock.format(new Date(item.starts_at));
  return item.kind === "task" ? start : `${start}–${clock.format(new Date(item.ends_at))}`;
}

export function calendarAgendaItems(events, tasks) {
  return [
    ...events.map(event => ({ ...event, kind: "event", key: `event-${event.event_id}` })),
    ...tasks.map(task => ({ ...task, starts_at: task.due_at, ends_at: task.due_at, kind: "task", key: `task-${task.todo_id}`, color: "slate" })),
  ].sort((a, b) => Number(Boolean(b.all_day)) - Number(Boolean(a.all_day)) || Date.parse(a.starts_at) - Date.parse(b.starts_at));
}

export function layoutTimedCalendarItems(items, dayStart, dayEnd) {
  const timed = items.filter(item => !item.all_day).map(item => {
    const start = Date.parse(item.starts_at);
    // Beri tenggat satu titik sebuah area klik tanpa mengubah waktu yang ditampilkan.
    const end = item.kind === "task" ? start + 20 * 60_000 : Date.parse(item.ends_at);
    return { item, start: Math.max(start, dayStart), end: Math.min(end, dayEnd) };
  }).filter(entry => entry.end > entry.start)
    .sort((a, b) => a.start - b.start || b.end - a.end);

  const result = [];
  const duration = dayEnd - dayStart;
  let columns = [];
  let group = [];

  function placeGroup() {
    for (const { item, start, end, column } of group) {
      result.push({ item, compact: end - start < 45 * 60_000, style: {
        top: `${100 * (start - dayStart) / duration}%`,
        height: `${100 * (end - start) / duration}%`,
        left: `${100 * column / columns.length}%`,
        width: `${100 / columns.length}%`,
      } });
    }
  }

  for (const entry of timed) {
    // Kelompok berakhir saat semua kolom bebas. Acara berikutnya kembali memakai lebar penuh.
    if (group.length && columns.every(end => end <= entry.start)) {
      placeGroup();
      columns = [];
      group = [];
    }
    const free = columns.findIndex(end => end <= entry.start);
    const column = free === -1 ? columns.length : free;
    columns[column] = entry.end;
    group.push({ ...entry, column });
  }
  placeGroup();
  return result;
}

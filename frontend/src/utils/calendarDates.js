const pad = (value) => String(value).padStart(2, "0");

export function calendarDateKey(date) {
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

// Tambah tanggal sipil, bukan 24 jam tetap, agar pergeseran DST tidak mengganti tanggal.
export function shiftCalendarDay(date, delta) {
  return new Date(date.getFullYear(), date.getMonth(), date.getDate() + delta);
}

export function monthGrid(date) {
  const first = new Date(date.getFullYear(), date.getMonth(), 1);
  const start = shiftCalendarDay(first, -((first.getDay() + 6) % 7));
  return Array.from({ length: 42 }, (_, index) => shiftCalendarDay(start, index));
}

export function calendarLocalBoundary(date) {
  // Jika perubahan DST melewati tengah malam, offset sesaat sebelumnya memetakan 00:00 ke awal hari yang nyata.
  const boundary = date.getHours() || date.getMinutes() ? new Date(date.getTime() - 1) : date;
  const offset = -boundary.getTimezoneOffset();
  return `${calendarDateKey(date)}T00:00:00${offset < 0 ? "-" : "+"}${pad(Math.trunc(Math.abs(offset) / 60))}:${pad(Math.abs(offset) % 60)}`;
}

export function calendarClockInput(date) {
  return `${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

export function calendarItemOnDay(item, day) {
  const key = calendarDateKey(day);
  if (item.all_day) {
    return item.starts_at.slice(0, 10) <= key && item.ends_at.slice(0, 10) > key;
  }
  const start = Date.parse(item.starts_at);
  const end = Date.parse(item.ends_at);
  return start < shiftCalendarDay(day, 1).getTime() && (item.kind === "task" ? start >= day.getTime() : end > day.getTime());
}

export function addISODate(date, delta) {
  const value = new Date(date + "T00:00:00Z");
  value.setUTCDate(value.getUTCDate() + delta);
  return value.toISOString().slice(0, 10);
}

// Setiap slot adalah satu jam nyata. Hari DST dapat mempunyai lebih sedikit atau lebih banyak slot.
export function calendarHours(day) {
  const end = shiftCalendarDay(day, 1).getTime();
  const hours = [];
  for (let start = day.getTime(); start < end; start += 3_600_000) {
    hours.push({ start, end: Math.min(start + 3_600_000, end) });
  }
  return hours;
}

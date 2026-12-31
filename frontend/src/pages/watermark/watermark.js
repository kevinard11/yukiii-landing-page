const date = (value) =>
  new Date(value + "T00:00:00Z").toLocaleDateString("en-GB", {
    day: "numeric",
    month: "short",
    year: "numeric",
    timeZone: "UTC",
  });

export function message({ custom, text, file, day, who, requested }) {
  if (custom) return text.trim();
  if (!file.trim() || !day || (who.trim() && !requested)) return "";
  const base = `This signature is valid only for ${file.trim()} on ${date(day)}.`;
  return who.trim()
    ? base + ` Based on request from ${who.trim()} on ${date(requested)}.`
    : base;
}

// Ukur kotak teks setelah rotasi. Batasi posisi agar tidak terpotong saat diunduh.
export function paint(canvas, source, text, style, white) {
  const { width: w, height: h } = source;
  if (canvas.width !== w) canvas.width = w;
  if (canvas.height !== h) canvas.height = h;
  const ctx = canvas.getContext("2d");
  ctx.resetTransform();
  ctx.clearRect(0, 0, w, h);
  if (white) {
    ctx.fillStyle = "white";
    ctx.fillRect(0, 0, w, h);
  }
  ctx.drawImage(source, 0, 0);
  if (!text) return;
  const lines = text
    .split(/\r?\n/)
    .flatMap((line) => line.match(/.{1,40}(?:\s+|$)|.{1,40}/gu) || [""]);
  const angle = (style.angle * Math.PI) / 180;
  const sin = Math.abs(Math.sin(angle)),
    cos = Math.abs(Math.cos(angle));
  ctx.font = "100px Arial, sans-serif";
  const width = Math.max(
    ...lines.map((l) => ctx.measureText(l.trim()).width),
    100,
  );
  const height = lines.length * 126;
  const boxW = width * cos + height * sin,
    boxH = width * sin + height * cos;
  const scale = (Math.min(w / boxW, h / boxH, h / 480) * style.size) / 100;
  const center = (length, box, pos) =>
    (box * scale) / 2 + ((length - box * scale) * pos) / 100;
  ctx.translate(center(w, boxW, style.x), center(h, boxH, style.y));
  ctx.rotate(angle);
  ctx.scale(scale, scale);
  ctx.fillStyle = `rgba(124,124,124,${style.opacity / 100})`;
  ctx.textBaseline = "middle";
  lines.forEach((line, i) =>
    ctx.fillText(line.trim(), -width / 2, (i - (lines.length - 1) / 2) * 126),
  );
  return { x: 1 - (boxW * scale) / w, y: 1 - (boxH * scale) / h };
}

export async function readImage(file) {
  if (!/\.(png|svg|jpe?g)$/i.test(file.name) || file.size > 10 * 1024 * 1024)
    throw Error("Pilih PNG, SVG, JPG, atau JPEG maksimal 10 MB.");
  // SVG hanya didekode sebagai gambar terisolasi, tanpa menyisipkan markup ke halaman.
  const url = URL.createObjectURL(file);
  try {
    const image = new Image();
    image.src = url;
    await image.decode();
    const w = image.naturalWidth,
      h = image.naturalHeight;
    if (!w || !h || w * h > 24000000)
      throw Error("Dimensi gambar tidak didukung. Maksimal 24 megapiksel.");
    const scale = Math.min(
      2400 / Math.max(w, h),
      file.name.toLowerCase().endsWith(".svg") ? 1600 / Math.max(w, h) : 1,
    );
    const source = document.createElement("canvas");
    source.width = Math.max(1, Math.round(w * scale));
    source.height = Math.max(1, Math.round(h * scale));
    source.getContext("2d").drawImage(image, 0, 0, source.width, source.height);
    return source;
  } finally {
    URL.revokeObjectURL(url);
  }
}

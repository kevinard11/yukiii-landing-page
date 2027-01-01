// Utamakan koordinat tempat (!3d…!4d…) daripada titik tengah tampilan Google Maps.
export function coordinates(input) {
  let text = input.trim();
  if (/^https?:\/\//i.test(text)) {
    try {
      const url = new URL(text);
      const place = text.match(/!3d(-?[\d.]+)!4d(-?[\d.]+)/);
      text = place
        ? place.slice(1).join(",")
        : url.searchParams.get("query") ||
          url.searchParams.get("q") ||
          url.searchParams.get("ll") ||
          "";
    } catch {
      return null;
    }
  }
  if (!/^-?\d+(?:\.\d+)?\s*,\s*-?\d+(?:\.\d+)?$/.test(text)) return null;
  const [lat, lng] = text.split(",").map(Number);
  return Math.abs(lat) <= 90 && Math.abs(lng) <= 180 ? { lat, lng } : null;
}

export async function thumbnail(file) {
  if (!["image/jpeg", "image/png", "image/webp"].includes(file.type) || file.size > 10485760)
    throw Error();
  const image = await createImageBitmap(file);
  try {
    const canvas = document.createElement("canvas");
    for (const width of [800, 560, 360, 240]) {
      const ratio = Math.min(1, width / Math.max(image.width, image.height));
      canvas.width = Math.max(1, Math.round(image.width * ratio));
      canvas.height = Math.max(1, Math.round(image.height * ratio));
      const ctx = canvas.getContext("2d");
      ctx.fillStyle = "white";
      ctx.fillRect(0, 0, canvas.width, canvas.height);
      ctx.drawImage(image, 0, 0, canvas.width, canvas.height);
      const data = canvas.toDataURL("image/jpeg", 0.78);
      if (data.length <= 80000) return data;
    }
    throw Error();
  } finally {
    image.close();
  }
}

// Pencarian lokal hanya membaca kegiatan bertitik pada itinerary yang sedang dibuka.
export function knownPlaces(items, query) {
  const terms = query.toLowerCase().trim().split(/\s+/);
  const found = new Map();
  for (const { point, title, place } of items) {
    if (!point) continue;
    const label = [place, title].filter(Boolean).join(" ").toLowerCase();
    if (!terms.every((term) => label.includes(term))) continue;
    found.set(point.lat + "," + point.lng, {
      name: place || title,
      address: place ? title : "",
      point,
    });
    if (found.size === 5) break;
  }
  return [...found.values()];
}

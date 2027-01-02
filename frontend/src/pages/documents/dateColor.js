// Warna asli baris tanggal TOK PKI adalah #00AFEF. Word dan browser memakai RGB.
export const defaultInk = [100, 26.8, 0, 6.3];
export function dateColor(ink) {
  const [c, m, y, k] =
    Array.isArray(ink) &&
    ink.length === 4 &&
    ink.every((v) => Number.isFinite(v) && v >= 0 && v <= 100)
      ? ink
      : defaultInk;
  const rgb = [c, m, y].map((v) => Math.round(255 * (1 - v / 100) * (1 - k / 100)));
  const [r, g, b] = rgb.map((v) => (v <= 10 ? v / 3294.6 : ((v / 255 + 0.055) / 1.055) ** 2.4));
  const luminance = 0.2126 * r + 0.7152 * g + 0.0722 * b;
  return {
    backgroundColor:
      "#" +
      rgb
        .map((v) => v.toString(16).padStart(2, "0"))
        .join("")
        .toUpperCase(),
    color: luminance > 0.179 ? "#000000" : "#FFFFFF",
  };
}

export function inkFromHex(value) {
  const hex = value.trim().replace(/^#/, "");
  if (!/^[0-9a-f]{6}$/i.test(hex)) return null;
  const rgb = hex.match(/../g).map((pair) => parseInt(pair, 16));
  const peak = Math.max(...rgb);
  if (!peak) return [0, 0, 0, 100];
  const percent = (ratio) => Math.round((1 - ratio) * 1000) / 10;
  return [...rgb.map((v) => percent(v / peak)), percent(peak / 255)];
}

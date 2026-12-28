// makeEditorBlock menormalisasi payload API menjadi data editor yang tetap berbentuk array.
export function makeEditorBlock(block, key) {
  const data = block.data || {};
  const listItems = Array.isArray(data.items) && data.items.length ? [...data.items] : [""];
  const rows = Array.isArray(data.rows) && data.rows.length
    ? data.rows.map((row) => [...row])
    : [["Kolom 1", "Kolom 2"], ["", ""]];
  const columnCount = Math.max(1, ...rows.map((row) => row.length));

  // Samakan jumlah kolom setiap baris supaya tabel dapat diedit seperti grid sungguhan.
  for (const row of rows) {
    while (row.length < columnCount) row.push("");
  }

  return {
    key,
    type: block.type,
    text: data.text || "",
    level: data.level || 2,
    variant: data.variant || "info",
    items: listItems,
    rows,
    imageID: data.image_id || null,
    altText: data.alt_text || "",
    pendingFile: null,
  };
}

// serializeBlocks mengubah input teks setiap editor block ke format JSON yang dipahami API.
export function serializeBlocks(blocks) {
  return blocks.map((block) => {
    switch (block.type) {
      case "heading":
        return { type: "heading", data: { level: Number(block.level), text: block.text } };
      case "paragraph":
      case "quote":
        return { type: block.type, data: { text: block.text } };
      case "callout":
        return { type: "callout", data: { text: block.text, variant: block.variant } };
      case "bullet_list":
      case "ordered_list":
        return {
          type: block.type,
          data: { items: block.items.map((item) => item.trim()).filter(Boolean) },
        };
      case "table":
        return {
          type: "table",
          data: { rows: block.rows.map((row) => row.map((cell) => cell.trim())) },
        };
      case "image":
        // File baru diunggah setelah halaman tersimpan dan hanya ID-nya masuk ke JSON API.
        return block.pendingFile ? null : { type: "image", data: { image_id: Number(block.imageID), alt_text: block.altText } };
      case "divider":
        return { type: "divider", data: {} };
      default:
        return null;
    }
  }).filter((block) => block !== null);
}

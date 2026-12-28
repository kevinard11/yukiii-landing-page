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

const textData = ({ text }) => ({ text });
const listData = ({ items }) => ({ items: items.map(item => item.trim()).filter(Boolean) });

const serializers = {
  heading: ({ level, text }) => ({ level: Number(level), text }),
  paragraph: textData,
  quote: textData,
  callout: ({ text, variant }) => ({ text, variant }),
  bullet_list: listData,
  ordered_list: listData,
  table: ({ rows }) => ({ rows: rows.map(row => row.map(cell => cell.trim())) }),
  // Gambar baru boleh masuk dokumen setelah unggahan memiliki ID.
  image: ({ pendingFile, imageID, altText }) => pendingFile ? null : { image_id: Number(imageID), alt_text: altText },
  divider: () => ({}),
};

export function serializeBlocks(blocks) {
  return blocks.flatMap(block => {
    const { type } = block;
    if (!Object.hasOwn(serializers, type)) return [];
    const data = serializers[type](block);
    return data ? [{ type, data }] : [];
  });
}

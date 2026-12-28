// Hanya kirim soal dan diagram yang dirujuk. Nama file lokal tidak menjadi URL publik.
function readImage(file) {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(reader.result.split(",")[1]);
    reader.onerror = () => reject(new Error("Diagram tidak terbaca"));
    reader.readAsDataURL(file);
  });
}
export async function uploadBank(files, api, progress) {
  const source = files.find((file) => file.name === "ccna.json");
  if (!source || source.size > 950000)
    throw new Error(
      "Pilih folder bank yang berisi ccna.json dan subfolder images.",
    );
  const questions = JSON.parse(await source.text());
  if (!Array.isArray(questions) || !questions.length || questions.length > 500)
    throw new Error("Pilih bank berisi 1–500 soal.");
  const images = new Map();
  for (const q of questions) {
    for (const name of q.images || []) {
      const file = files.find(
        (f) =>
          f.webkitRelativePath ===
          source.webkitRelativePath.replace(/ccna\.json$/, "images/" + name),
      );
      if (!file || file.size > 740000 || !name.endsWith(".png"))
        throw new Error("Periksa diagram " + name);
      images.set(name, file);
    }
  }
  const digests = new Map();
  for (const [name, file] of images) {
    progress(
      "Mengimpor diagram " + (digests.size + 1) + " dari " + images.size,
    );
    digests.set(name, await api("image", await readImage(file)));
  }
  for (const q of questions)
    q.images = (q.images || []).map((name) => digests.get(name));
  return api("import", questions);
}

import { expect, it, vi } from "vitest";
import { h, ref } from "vue";
import { renderToString } from "vue/server-renderer";
import PageDocumentContent from "../src/components/PageDocumentContent.vue";
import { usePagesData } from "../src/composables/usePagesData.js";
import { useTodoData } from "../src/composables/useTodoData.js";
import * as pages from "../src/services/pageService.js";
import * as todos from "../src/services/todoService.js";
import { clearAuthSession } from "../src/stores/authSession.js";

vi.mock("../src/services/pageService.js");
vi.mock("../src/services/todoService.js");
vi.mock("../src/stores/authSession.js", () => ({ clearAuthSession: vi.fn() }));

it("memilih tampilan perintah, diagram, dan tabel biasa tanpa merender HTML pengguna", async () => {
  const blocks = [
    { type: "heading", data: { text: "Panduan", level: 2 } },
    { type: "table", data: { rows: [["Terminal · VPS", "Perintah"], ["Status", "make vps-ps"]] } },
    { type: "table", data: { rows: [["Topologi · Dev", "Koneksi", "Tujuan"], ["UI", "HTTP", "API"]] } },
    { type: "table", data: { rows: [["Nama"], ["<b>teks</b>"]] } },
    { type: "image", data: { image_id: 4, alt_text: "Foto" } },
    { type: "constructor", data: {} },
  ];
  const html = await renderToString(h(PageDocumentContent, {
    selectedPage: { page_id: 2, content: { blocks } }, imageURLs: { 4: "https://example.org/photo" },
  }));
  expect(html).toContain('id="page-section-0"');
  expect(html).toContain("Salin perintah Status");
  expect(html).toContain('class="topology"');
  expect(html).toContain("&lt;b&gt;teks&lt;/b&gt;");
  expect(html).toContain('alt="Foto"');
});

it("respons lama tidak menimpa dokumen baru atau membuka URL gambar yang tidak valid", async () => {
  const view = usePagesData({ requestedPageID: ref(null) });
  let resolveOld;
  pages.getPage.mockReturnValueOnce(new Promise(resolve => { resolveOld = resolve; }))
    .mockResolvedValueOnce({ page_id: 2, images: [{ image_id: 8 }] });
  pages.getPageImage.mockResolvedValueOnce({ access_url: "file:///invalid" });
  const pending = view.selectPage(1);
  await view.selectPage(2);
  resolveOld({ page_id: 1 });
  await pending;
  expect(view.selectedPage.value.page_id).toBe(2);
  expect(view.imageURLs.value[8]).toBe("");
  expect(view.loadingDetail.value).toBe(false);
});

it("mengunggah gambar setelah halaman dibuat lalu menyimpan ID tanpa file lokal", async () => {
  const view = usePagesData({ requestedPageID: ref(null) });
  pages.createPage.mockResolvedValueOnce({ page_id: 41 });
  pages.uploadPageImage.mockResolvedValueOnce({ image_id: 7 });
  const block = { type: "image", pendingFile: { name: "foto.png" }, altText: "Foto" };
  await view.persistPage({ title: "Tes", blocks: [block], todoIDs: ["2"] }, null);
  expect(pages.createPage).toHaveBeenCalledWith({ title: "Tes", content: { version: 1, blocks: [] }, todo_ids: [2] });
  expect(pages.updatePage).toHaveBeenCalledWith(41, {
    content: { version: 1, blocks: [{ type: "image", data: { image_id: 7, alt_text: "Foto" } }] },
  });
});

it("mengedit task tanpa menyentuh relasi tidak mengirim ulang links", async () => {
  const view = useTodoData({});
  const close = vi.fn();
  todos.listTodos.mockResolvedValueOnce([]);
  await view.submitForm({ title: "Tes", description: "", status: "todo", priority: "low" }, 9, false, close);
  expect(todos.updateTodo.mock.calls[0][1]).not.toHaveProperty("links");
  expect(close).toHaveBeenCalledOnce();
});

it("sesi kedaluwarsa tetap diarahkan ke login", async () => {
  const router = { replace: vi.fn() };
  const view = useTodoData(router);
  todos.listTodos.mockRejectedValueOnce({ status: 401 });
  await view.loadTodos();
  expect(clearAuthSession).toHaveBeenCalledOnce();
  expect(router.replace).toHaveBeenCalledWith({ name: "login" });
  expect(view.loading.value).toBe(false);
});

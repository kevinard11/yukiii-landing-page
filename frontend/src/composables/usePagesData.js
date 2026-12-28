import { ref } from "vue";
import { useWorkspaceFeedback } from "./useWorkspaceFeedback.js";
import { serializeBlocks } from "../utils/pageBlocks.js";
import { listTodos } from "../services/todoService.js";
import {
  createPage,
  deletePage,
  deletePageImage,
  getPage,
  getPageImage,
  listPages,
  setPageFavorite,
  updatePage,
  uploadPageImage,
} from "../services/pageService.js";

export function usePagesData({ router, requestedPageID }) {
  const { errorMessage, successMessage, handleRequestError } =
    useWorkspaceFeedback(router, "Permintaan Pages gagal.");
  const pages = ref([]);
  const todoOptions = ref([]);
  const selectedPageID = ref(null);
  const selectedPage = ref(null);
  const imageURLs = ref({});
  const loadingPages = ref(true);
  const loadingDetail = ref(false);
  const saving = ref(false);
  const deletingImageID = ref(null);
  const favoriteOnly = ref(false);
  const detailRequestVersion = ref(0);

  // loadPages membaca seluruh halaman dan memilih dokumen yang diminta atau halaman pertama.
  async function loadPages(preferredPageID = selectedPageID.value, listOnly = false) {
    const requestedAtStart = requestedPageID.value;
    loadingPages.value = true;
    errorMessage.value = "";
    try {
      pages.value = await listPages({ favoriteOnly: favoriteOnly.value });
      // Respons daftar yang datang belakangan tidak boleh mengganti dokumen dari tautan baru.
      if (listOnly || requestedPageID.value !== requestedAtStart) return;
      const nextPageID = pages.value.some((page) => page.page_id === preferredPageID)
        ? preferredPageID
        : pages.value[0]?.page_id || null;

      if (nextPageID) {
        await selectPage(nextPageID);
      } else {
        selectedPageID.value = null;
        selectedPage.value = null;
        imageURLs.value = {};
      }
    } catch (error) {
      await handleRequestError(error);
    } finally {
      loadingPages.value = false;
    }
  }

  // togglePageFavorite menyimpan favorit melalui API lalu menyegarkan list dan detail halaman.
  async function togglePageFavorite(page) {
    errorMessage.value = "";
    try {
      await setPageFavorite(page.page_id, !page.is_favorite);
      if (requestedPageID.value === page.page_id) await selectPage(page.page_id);
      await loadPages(page.page_id, Boolean(requestedPageID.value));
    } catch (error) {
      await handleRequestError(error);
    }
  }

  // loadTodoOptions menyediakan task milik user untuk relasi opsional page-task.
  async function loadTodoOptions() {
    try {
      todoOptions.value = await listTodos();
    } catch (error) {
      // Halaman tetap bisa digunakan saat daftar task belum tersedia.
      if (error.status === 401) await handleRequestError(error);
    }
  }

  // URL dari penyimpanan hanya boleh memakai HTTP(S). Teks dokumen tetap dirender oleh Vue sebagai teks.
  function safePageImageURL(value) {
    try {
      const parsed = new URL(value);
      return ["http:", "https:"].includes(parsed.protocol) && !parsed.username && !parsed.password
        ? parsed.href
        : "";
    } catch {
      return "";
    }
  }

  function hideUnavailableImage(imageID) {
    delete imageURLs.value[imageID];
  }

  // selectPage meminta detail halaman dan URL sementara gambar tanpa menghalangi konten teks.
  async function selectPage(pageID) {
    const requestVersion = ++detailRequestVersion.value;
    selectedPageID.value = pageID;
    selectedPage.value = null;
    imageURLs.value = {};
    loadingDetail.value = true;
    errorMessage.value = "";

    try {
      const detail = await getPage(pageID);
      if (requestVersion !== detailRequestVersion.value) return;
      selectedPage.value = detail;

      // Setiap URL gambar dibuat terpisah dan memiliki masa berlaku dari backend.
      const imageResults = await Promise.allSettled(
        (detail.images || []).map(async (image) => {
          const access = await getPageImage(pageID, image.image_id);
          return [image.image_id, safePageImageURL(access.access_url)];
        }),
      );
      if (requestVersion !== detailRequestVersion.value) return;

      const urls = {};
      for (const result of imageResults) {
        if (result.status === "fulfilled") {
          const [imageID, accessURL] = result.value;
          urls[imageID] = accessURL;
        } else if (result.reason?.status === 401) {
          await handleRequestError(result.reason);
          return;
        }
      }
      imageURLs.value = urls;
    } catch (error) {
      if (requestVersion === detailRequestVersion.value) await handleRequestError(error);
    } finally {
      if (requestVersion === detailRequestVersion.value) loadingDetail.value = false;
    }
  }

  async function persistPage(form, pageID) {
    const imageBlocks = form.blocks.filter((block) => block.type === "image" && block.pendingFile);
    const body = {
      title: form.title.trim(),
      content: { version: 1, blocks: serializeBlocks(form.blocks) },
      todo_ids: form.todoIDs.map(Number),
    };

    const savedPage = pageID
      ? await updatePage(pageID, body)
      : await createPage(body);
    // Upload sesudah page punya ID; PATCH berikut menambahkan blok image ke dokumen final.
    for (const block of imageBlocks) {
      const uploaded = await uploadPageImage(savedPage.page_id, block.pendingFile, block.altText.trim());
      block.imageID = uploaded.image_id;
      block.pendingFile = null;
    }
    if (imageBlocks.length) {
      await updatePage(savedPage.page_id, {
        content: { version: 1, blocks: serializeBlocks(form.blocks) },
      });
    }
    return savedPage.page_id;
  }

  async function removeImage(form, image, editingPageID) {
    deletingImageID.value = image.image_id;
    errorMessage.value = "";
    try {
      const pageID = editingPageID || selectedPage.value?.page_id;
      if (!pageID) return;
      await deletePageImage(pageID, image.image_id);
      const blockIndex = form.blocks.findIndex((block) => block.imageID === image.image_id);
      if (blockIndex >= 0) form.blocks.splice(blockIndex, 1);
      successMessage.value = "Gambar berhasil dihapus.";
      await selectPage(pageID);
      await loadPages(null, true);
    } catch (error) {
      await handleRequestError(error);
    } finally {
      deletingImageID.value = null;
    }
  }

  return {
    pages, todoOptions, selectedPageID, selectedPage, imageURLs, loadingPages, loadingDetail,
    saving, deletingImageID, favoriteOnly, errorMessage, successMessage, handleRequestError,
    loadPages, selectPage, togglePageFavorite, loadTodoOptions, hideUnavailableImage,
    persistPage, removePage: deletePage, removeImage,
  };
}

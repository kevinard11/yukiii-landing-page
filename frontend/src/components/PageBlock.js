import { h } from "vue";
import PageImageBlock from "./PageImageBlock.vue";
import PageTableBlock from "./PageTableBlock.vue";

function list(tag) {
  return ({ items }) => h(tag, { class: "page-content-list" },
    items.map((item, key) => h("li", { key }, item)));
}

// Hanya tipe yang didaftarkan boleh menghasilkan elemen. Isi dokumen tetap berupa teks.
const renderers = {
  heading: ({ level, text }, { index }) => h(`h${level}`, {
    id: "page-section-" + index, tabindex: -1, class: "page-content-heading",
  }, text),
  paragraph: ({ text }) => h("p", { class: "page-content-paragraph" }, text),
  quote: ({ text }) => h("blockquote", { class: "page-content-quote" }, text),
  callout: ({ text, variant }) => h("aside", {
    class: ["page-content-callout", "callout-" + (variant || "info")],
  }, text),
  bullet_list: list("ul"),
  ordered_list: list("ol"),
  divider: () => h("hr", { class: "page-content-divider" }),
  table: ({ rows }, { pageId, index }) => h(PageTableBlock, { rows, tableKey: pageId + "-" + index }),
  image: (data, { imageUrl }, emit) => h(PageImageBlock, {
    data, url: imageUrl, onImageError: id => emit("image-error", id),
  }),
};

export default function PageBlock(props, { emit }) {
  const { type, data } = props.block;
  return Object.hasOwn(renderers, type) ? renderers[type](data, props, emit) : null;
}

PageBlock.props = ["block", "index", "pageId", "imageUrl"];
PageBlock.emits = ["image-error"];

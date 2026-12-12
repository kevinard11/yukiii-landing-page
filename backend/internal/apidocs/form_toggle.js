(() => {
  const buttonClass = "kevinside-input-mode-button";

  // Membaca JSON dari editor dan memastikan body berbentuk object.
  function parseBody(textarea) {
    try {
      // JSON.parse dapat gagal sementara ketika pengguna sedang mengetik JSON yang belum lengkap.
      const value = JSON.parse(textarea.value || "{}");
      return value && typeof value === "object" && !Array.isArray(value)
        ? value
        : {};
    } catch {
      return null;
    }
  }

  // Memperbarui nilai bertingkat pada object body berdasarkan nama field.
  function setPath(target, path, value) {
    const parts = path.split(".");
    const writeField = (object, key, field) =>
      Object.defineProperty(object, key, {
        value: field,
        writable: true,
        enumerable: true,
        configurable: true,
      });

    let current = target;
    for (const part of parts.slice(0, -1)) {
      // Field JSON hanya boleh menelusuri properti milik object itu sendiri.
      const existing = Object.getOwnPropertyDescriptor(current, part)?.value;
      const child = existing && typeof existing === "object" ? existing : {};
      writeField(current, part, child);
      current = child;
    }
    writeField(current, parts[parts.length - 1], value);
  }

  // Mengubah object body bertingkat menjadi daftar field untuk mode form.
  function flatten(value, prefix = "", fields = []) {
    Object.entries(value || {}).forEach(([key, child]) => {
      const path = prefix ? `${prefix}.${key}` : key;
      if (child && typeof child === "object" && !Array.isArray(child)) {
        flatten(child, path, fields);
      } else {
        fields.push({ path, value: child });
      }
    });
    return fields;
  }

  // Menyinkronkan hasil edit form kembali ke editor JSON Swagger.
  function updateTextarea(textarea, value) {
    // Setter native dan event input memberi tahu Swagger bahwa isi body telah berubah.
    const setter = Object.getOwnPropertyDescriptor(
      HTMLTextAreaElement.prototype,
      "value",
    ).set;
    setter.call(textarea, JSON.stringify(value, null, 2));
    textarea.dispatchEvent(new Event("input", { bubbles: true }));
  }

  // Menambahkan pilihan JSON dan form pada editor request body Swagger.
  function addInputModes(textarea) {
    const bodyParameter = textarea.closest(".body-param");
    // Swagger dapat merender ulang operasi; dataset mencegah toolbar dipasang dua kali.
    if (!bodyParameter || bodyParameter.dataset.kevInsideModes === "ready")
      return;

    const toolbar = document.createElement("div");
    toolbar.className = "kevinside-input-mode-toolbar";

    const jsonButton = document.createElement("button");
    jsonButton.type = "button";
    jsonButton.className = `btn ${buttonClass}`;
    jsonButton.textContent = "JSON";
    jsonButton.setAttribute("aria-pressed", "true");

    const formButton = document.createElement("button");
    formButton.type = "button";
    formButton.className = `btn ${buttonClass}`;
    formButton.textContent = "Form";
    formButton.setAttribute("aria-pressed", "false");

    const form = document.createElement("div");
    form.className = "kevinside-request-form";
    form.hidden = true;

    const status = document.createElement("p");
    status.className = "kevinside-request-form-status";
    status.setAttribute("role", "status");

    toolbar.append(jsonButton, formButton);
    bodyParameter.prepend(toolbar, form, status);
    bodyParameter.dataset.kevInsideModes = "ready";

    const showMode = (mode) => {
      // Tampilkan hanya editor terpilih dan perbarui status tombol untuk pembaca layar.
      const isForm = mode === "form";
      const editor = textarea.closest(".body-param__text") || textarea;
      editor.hidden = isForm;
      form.hidden = !isForm;
      status.hidden = !isForm;
      jsonButton.setAttribute("aria-pressed", String(!isForm));
      formButton.setAttribute("aria-pressed", String(isForm));

      if (!isForm) return;
      const value = parseBody(textarea);
      if (value === null) {
        status.textContent =
          "JSON belum valid. Perbaiki body di mode JSON, lalu coba lagi.";
        form.replaceChildren();
        return;
      }

      status.textContent =
        "Perubahan pada kolom form akan dikirim sebagai JSON.";
      form.replaceChildren();
      const fields = flatten(value);
      if (fields.length === 0) {
        status.textContent =
          "Body ini belum memiliki kolom yang dapat ditampilkan.";
        return;
      }

      fields.forEach(({ path, value: initialValue }) => {
        const row = document.createElement("label");
        row.className = "kevinside-request-form-field";
        const title = document.createElement("span");
        title.textContent = path;

        const input = document.createElement("input");
        input.type = typeof initialValue === "boolean" ? "checkbox" : "text";
        input.setAttribute("aria-label", path);
        if (input.type === "checkbox") {
          input.checked = initialValue;
        } else {
          input.value = initialValue == null ? "" : String(initialValue);
          if (/password/i.test(path)) input.type = "password";
        }

        input.addEventListener("input", () => {
          // Baca JSON terkini agar perubahan field ini tidak menimpa field lainnya.
          const current = parseBody(textarea) || {};
          let nextValue =
            input.type === "checkbox" ? input.checked : input.value;
          // Pertahankan tipe number agar Swagger mengirim angka, bukan string.
          if (typeof initialValue === "number" && input.value.trim() !== "") {
            const numberValue = Number(input.value);
            nextValue = Number.isFinite(numberValue)
              ? numberValue
              : input.value;
          }
          setPath(current, path, nextValue);
          updateTextarea(textarea, current);
        });

        row.append(title, input);
        form.append(row);
      });
    };

    jsonButton.addEventListener("click", () => showMode("json"));
    formButton.addEventListener("click", () => showMode("form"));
  }

  // Memasang tampilan form sekali agar kontrol tambahan mudah dibaca.
  function installStyles() {
    if (document.getElementById("kevinside-request-form-styles")) return;
    const style = document.createElement("style");
    style.id = "kevinside-request-form-styles";
    style.textContent = `
      .kevinside-input-mode-toolbar { display:flex; gap:8px; margin:8px 0; }
      .kevinside-input-mode-button[aria-pressed="true"] { background:#3b4151; color:#fff; }
      .kevinside-request-form { display:grid; grid-template-columns:repeat(auto-fit,minmax(220px,1fr)); gap:12px; padding:12px; border:1px solid #d8dde7; border-radius:4px; }
      .kevinside-request-form-field { display:flex; flex-direction:column; gap:5px; font-weight:600; }
      .kevinside-request-form-field input { box-sizing:border-box; min-height:36px; padding:7px 9px; border:1px solid #aeb6c2; border-radius:3px; font:inherit; font-weight:400; }
      .kevinside-request-form-field input[type="checkbox"] { align-self:flex-start; min-height:20px; }
      .kevinside-request-form-status { margin:8px 0; color:#3b4151; }
    `;
    document.head.append(style);
  }

  function scan() {
    document
      .querySelectorAll(".opblock .body-param textarea")
      .forEach(addInputModes);
  }

  installStyles();
  scan();
  new MutationObserver(scan).observe(document.getElementById("swagger-ui"), {
    childList: true,
    subtree: true,
  });
})();

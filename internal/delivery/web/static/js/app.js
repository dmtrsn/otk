(() => {
  "use strict";

  const menuButton = document.querySelector("[data-menu-toggle]");
  const menu = document.querySelector("[data-menu]");
  if (menuButton && menu) {
    menuButton.addEventListener("click", () => {
      const open = menu.classList.toggle("open");
      menuButton.setAttribute("aria-expanded", String(open));
    });
    document.addEventListener("click", (event) => {
      if (!menu.classList.contains("open")) return;
      if (menu.contains(event.target) || menuButton.contains(event.target)) return;
      menu.classList.remove("open");
      menuButton.setAttribute("aria-expanded", "false");
    });
  }

  document.querySelectorAll(".submenu-toggle").forEach((button) => {
    button.addEventListener("click", () => {
      const item = button.closest(".has-submenu");
      if (!item) return;
      const open = item.classList.toggle("submenu-open");
      button.setAttribute("aria-expanded", String(open));
    });
  });

  document.querySelectorAll("[data-auto-submit]").forEach((field) => {
    field.addEventListener("change", () => field.form?.requestSubmit());
  });

  document.querySelectorAll("[data-color-pair]").forEach((pair) => {
    const picker = pair.querySelector("[data-color-picker]");
    const hex = pair.querySelector("[data-color-hex]");
    if (!picker || !hex) return;
    const isHexColor = (value) => /^#[0-9a-f]{6}$/i.test(value.trim());
    picker.addEventListener("input", () => {
      hex.value = picker.value.toUpperCase();
    });
    hex.addEventListener("input", () => {
      if (isHexColor(hex.value)) picker.value = hex.value;
    });
  });

  document.querySelectorAll("[data-submit-state]").forEach((form) => {
    const button = form.querySelector("[data-submit-button]");
    if (!button) return;
    const label = button.textContent;
    const reset = () => {
      button.disabled = false;
      button.textContent = label;
      form.removeAttribute("aria-busy");
    };
    form.addEventListener("submit", () => {
      if (!form.checkValidity() || button.disabled) return;
      button.disabled = true;
      button.textContent = "Сохранение…";
      form.setAttribute("aria-busy", "true");
    });
    window.addEventListener("pageshow", reset);
  });

  document.querySelectorAll("[data-password-toggle]").forEach((button) => {
    button.addEventListener("click", () => {
      const input = button.closest(".password-wrap")?.querySelector("[data-password]");
      if (!input) return;
      const visible = input.type === "text";
      input.type = visible ? "password" : "text";
      button.setAttribute("aria-label", visible ? "Показать пароль" : "Скрыть пароль");
    });
  });

  const openDialog = (id) => {
    const dialog = document.getElementById(id);
    if (!dialog) return;
    if (typeof dialog.showModal === "function") dialog.showModal();
    else dialog.setAttribute("open", "");
    dialog.querySelector("input:not([type=hidden]), select, textarea, button")?.focus();
  };

  document.querySelectorAll("[data-dialog-open]").forEach((button) => {
    button.addEventListener("click", () => openDialog(button.dataset.dialogOpen));
  });

  document.querySelectorAll("[data-dialog]").forEach((dialog) => {
    dialog.querySelectorAll("[data-dialog-close]").forEach((button) => {
      button.addEventListener("click", () => dialog.close());
    });
    dialog.addEventListener("click", (event) => {
      if (event.target === dialog) dialog.close();
    });
  });

  document.querySelectorAll("[data-open-dialog]").forEach((marker) => {
    openDialog(marker.dataset.openDialog);
  });

  document.querySelectorAll("form[data-confirm]").forEach((form) => {
    form.addEventListener("submit", (event) => {
      if (!window.confirm(form.dataset.confirm)) event.preventDefault();
    });
  });

  document.querySelectorAll("[data-confirm-button]").forEach((button) => {
    button.addEventListener("click", (event) => {
      if (!window.confirm(button.dataset.confirmButton)) event.preventDefault();
    });
  });

  document.querySelectorAll("[data-accordion]").forEach((accordion) => {
    accordion.querySelectorAll("details").forEach((details) => {
      details.addEventListener("toggle", () => {
        if (!details.open) return;
        accordion.querySelectorAll("details[open]").forEach((other) => {
          if (other !== details) other.open = false;
        });
      });
    });
  });

  const copyText = async (value, button) => {
    if (!value) return;
    try {
      await navigator.clipboard.writeText(value);
    } catch {
      const field = document.createElement("textarea");
      field.value = value;
      field.setAttribute("readonly", "");
      field.style.position = "fixed";
      field.style.opacity = "0";
      document.body.appendChild(field);
      field.select();
      document.execCommand("copy");
      field.remove();
    }
    if (!button) return;
    const previous = button.textContent;
    if (previous && previous.trim()) {
      button.textContent = "Скопировано";
      window.setTimeout(() => {
        button.textContent = previous;
      }, 1600);
    } else {
      button.classList.add("copied");
      window.setTimeout(() => button.classList.remove("copied"), 1600);
    }
  };

  document.querySelectorAll("[data-copy]").forEach((button) => {
    button.addEventListener("click", () => {
      const explicit = button.getAttribute("data-copy-text");
      if (explicit) {
        copyText(explicit, button);
        return;
      }
      const field = button.closest(".copy-result, .upload-success")?.querySelector("[data-copy-value]")
        || document.querySelector("[data-copy-value]");
      copyText(field?.value || "", button);
    });
  });

  document.querySelectorAll("[data-upload-form]").forEach((form) => {
    const input = form.querySelector("[data-upload-input]");
    const zone = form.querySelector("[data-upload-zone]");
    const empty = form.querySelector("[data-upload-empty]");
    const selected = form.querySelector("[data-upload-selected]");
    const nameNode = form.querySelector("[data-upload-name]");
    const statusNode = form.querySelector("[data-upload-status]");
    const statusIcon = form.querySelector("[data-upload-status-icon]");
    const statusText = form.querySelector("[data-upload-status-text]");
    const titleInput = form.querySelector("[data-upload-title]");
    const clearButton = form.querySelector("[data-upload-clear]");
    const submit = form.querySelector("[data-upload-submit]");
    if (!input || !zone || !empty || !selected || !nameNode || !statusNode || !statusText || !submit) return;

    const formatSize = (bytes) => {
      if (bytes < 1024) return `${bytes} Б`;
      if (bytes < 1048576) return `${(bytes / 1024).toFixed(1)} КБ`;
      return `${(bytes / 1048576).toFixed(1)} МБ`;
    };

    const syncSelection = () => {
      const file = input.files && input.files[0];
      if (!file) {
        zone.classList.remove("has-file");
        empty.hidden = false;
        selected.hidden = true;
        submit.disabled = true;
        nameNode.textContent = "";
        statusText.textContent = "Файл не выбран";
        if (statusIcon) statusIcon.hidden = true;
        if (titleInput) titleInput.placeholder = "Необязательно — подставится имя файла";
        return;
      }
      zone.classList.add("has-file");
      empty.hidden = true;
      selected.hidden = false;
      submit.disabled = false;
      nameNode.textContent = file.name;
      statusText.textContent = `Выбран: ${file.name} · ${formatSize(file.size)}`;
      if (statusIcon) statusIcon.hidden = false;
      if (titleInput) titleInput.placeholder = `Необязательно — будет «${file.name}»`;
    };

    input.addEventListener("change", syncSelection);
    clearButton?.addEventListener("click", (event) => {
      event.preventDefault();
      event.stopPropagation();
      input.value = "";
      syncSelection();
      input.click();
    });
    syncSelection();
  });

  document.querySelectorAll(".files-row-new").forEach((row) => {
    const clearHighlight = () => row.classList.remove("files-row-new");
    row.addEventListener("animationend", clearHighlight, { once: true });
    window.setTimeout(clearHighlight, 5000);
  });

  const safeEditorURL = (value, image = false) => {
    value = value.trim();
    if (!value) return false;
    if (value.startsWith("/") && !value.startsWith("//")) return true;
    try {
      const parsed = new URL(value);
      if (parsed.protocol === "https:") return true;
      return !image && ["http:", "mailto:", "tel:"].includes(parsed.protocol);
    } catch {
      return false;
    }
  };
  const imageSizes = new Set(["25", "50", "75", "100"]);

  document.querySelectorAll("[data-rich-editor]").forEach((editor) => {
    const source = editor.querySelector("[data-editor-source]");
    const surface = editor.querySelector("[data-editor-surface]");
    const toolbar = editor.querySelector("[data-editor-toolbar]");
    if (!source || !surface || !toolbar || !("contentEditable" in surface)) return;

    const initial = document.createElement("template");
    initial.innerHTML = source.value;
    initial.content.querySelectorAll("script, style, iframe, object, embed, template").forEach((node) => node.remove());
    initial.content.querySelectorAll("*").forEach((node) => {
      [...node.attributes].forEach((attribute) => {
        if (attribute.name.startsWith("on") || attribute.name === "style") node.removeAttribute(attribute.name);
      });
    });
    surface.replaceChildren(initial.content.cloneNode(true));

    const sync = () => {
      source.value = surface.innerHTML;
    };
    let savedRange = null;

    const captureSelection = () => {
      const selection = window.getSelection();
      if (!selection || !selection.rangeCount) return "";
      const range = selection.getRangeAt(0);
      if (!surface.contains(range.commonAncestorContainer)) return "";
      savedRange = range.cloneRange();
      return range.toString();
    };

    const restoreSelection = () => {
      surface.focus();
      const selection = window.getSelection();
      if (!selection) return null;
      let range = savedRange;
      if (!range || !surface.contains(range.commonAncestorContainer)) {
        range = document.createRange();
        range.selectNodeContents(surface);
        range.collapse(false);
      }
      selection.removeAllRanges();
      selection.addRange(range);
      return range;
    };

    const insertNode = (node) => {
      const range = restoreSelection();
      if (!range) return;
      range.deleteContents();
      range.insertNode(node);
      range.setStartAfter(node);
      range.collapse(true);
      const selection = window.getSelection();
      selection?.removeAllRanges();
      selection?.addRange(range);
      savedRange = range.cloneRange();
      sync();
    };

    const setDialogError = (dialog, message) => {
      const error = dialog.querySelector("[data-editor-dialog-error]");
      if (!error) return;
      error.textContent = message;
      error.hidden = !message;
    };

    const closeDialog = (dialog) => {
      if (dialog.open && typeof dialog.close === "function") dialog.close();
    };

    const openDialog = (kind) => {
      const dialog = editor.querySelector(`[data-editor-dialog="${kind}"]`);
      if (!dialog) return;
      const selectedText = captureSelection();
      setDialogError(dialog, "");
      if (kind === "link") {
        const text = dialog.querySelector("[data-editor-link-text]");
        const url = dialog.querySelector("[data-editor-link-url]");
        const newWindow = dialog.querySelector("[data-editor-link-new-window]");
        if (text) text.value = selectedText;
        if (url) url.value = "";
        if (newWindow) newWindow.checked = false;
      } else {
        const url = dialog.querySelector("[data-editor-image-url]");
        const alt = dialog.querySelector("[data-editor-image-alt]");
        const size = dialog.querySelector("[data-editor-image-size]");
        if (url) url.value = "";
        if (alt) alt.value = "";
        if (size) size.value = "100";
      }
      if (typeof dialog.showModal === "function") dialog.showModal();
      else dialog.setAttribute("open", "");
      dialog.querySelector("input, select")?.focus();
    };

    toolbar.hidden = false;
    surface.hidden = false;
    source.hidden = true;

    toolbar.addEventListener("mousedown", (event) => event.preventDefault());
    toolbar.querySelectorAll("[data-editor-command]").forEach((button) => {
      button.addEventListener("click", () => {
        surface.focus();
        document.execCommand(button.dataset.editorCommand, false, button.dataset.editorValue || null);
        sync();
      });
    });
    toolbar.querySelector("[data-editor-link]")?.addEventListener("click", () => {
      openDialog("link");
    });
    toolbar.querySelector("[data-editor-image]")?.addEventListener("click", () => {
      openDialog("image");
    });
    editor.querySelectorAll("[data-editor-dialog]").forEach((dialog) => {
      dialog.querySelectorAll("[data-editor-dialog-close]").forEach((button) => {
        button.addEventListener("click", () => closeDialog(dialog));
      });
      dialog.addEventListener("click", (event) => {
        if (event.target === dialog) closeDialog(dialog);
      });
    });
    editor.querySelector("[data-editor-link-submit]")?.addEventListener("click", () => {
      const dialog = editor.querySelector('[data-editor-dialog="link"]');
      const text = dialog?.querySelector("[data-editor-link-text]")?.value.trim() || "";
      const url = dialog?.querySelector("[data-editor-link-url]")?.value.trim() || "";
      const newWindow = dialog?.querySelector("[data-editor-link-new-window]")?.checked;
      if (!dialog) return;
      if (!text) {
        setDialogError(dialog, "Введите текст ссылки.");
        return;
      }
      if (!safeEditorURL(url)) {
        setDialogError(dialog, "Укажите безопасный адрес ссылки.");
        return;
      }
      const link = document.createElement("a");
      link.href = url;
      link.textContent = text;
      if (newWindow) {
        link.target = "_blank";
        link.rel = "noopener noreferrer";
      }
      insertNode(link);
      closeDialog(dialog);
    });
    editor.querySelector("[data-editor-image-submit]")?.addEventListener("click", () => {
      const dialog = editor.querySelector('[data-editor-dialog="image"]');
      const url = dialog?.querySelector("[data-editor-image-url]")?.value.trim() || "";
      const alt = dialog?.querySelector("[data-editor-image-alt]")?.value.trim() || "";
      const size = dialog?.querySelector("[data-editor-image-size]")?.value || "";
      if (!dialog) return;
      if (!safeEditorURL(url, true)) {
        setDialogError(dialog, "Укажите HTTPS-адрес или внутренний путь к изображению.");
        return;
      }
      if (!imageSizes.has(size)) {
        setDialogError(dialog, "Выберите размер изображения.");
        return;
      }
      const image = document.createElement("img");
      image.src = url;
      image.alt = alt;
      image.dataset.size = size;
      insertNode(image);
      closeDialog(dialog);
    });
    surface.addEventListener("input", sync);
    surface.addEventListener("paste", (event) => {
      const text = event.clipboardData?.getData("text/plain");
      if (text === undefined) return;
      event.preventDefault();
      document.execCommand("insertText", false, text);
    });
    surface.addEventListener("drop", (event) => event.preventDefault());
    editor.closest("form")?.addEventListener("submit", sync);
  });

  const cookieNote = document.querySelector("[data-cookie-note]");
  if (cookieNote) {
    let accepted = false;
    try {
      accepted = localStorage.getItem("otk-cookie-note") === "accepted";
    } catch {
      accepted = false;
    }
    if (!accepted) cookieNote.hidden = false;
    cookieNote.querySelector("[data-cookie-accept]")?.addEventListener("click", () => {
      cookieNote.hidden = true;
      try {
        localStorage.setItem("otk-cookie-note", "accepted");
      } catch {
        // The notice can still be closed for the current page.
      }
    });
  }
})();

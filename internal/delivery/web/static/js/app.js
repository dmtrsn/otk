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

  document.querySelectorAll(".has-submenu").forEach((item) => {
    const button = item.querySelector(":scope > .submenu-toggle");
    if (!button) return;
    const setOpen = (open, suppressFocus = false) => {
      item.classList.toggle("submenu-open", open);
      item.classList.toggle("submenu-closed", !open && suppressFocus);
      button.setAttribute("aria-expanded", String(open));
    };
    button.addEventListener("click", () => {
      const open = item.classList.contains("submenu-open");
      setOpen(!open, open);
    });
    item.addEventListener("pointerenter", (event) => {
      if (event.pointerType === "mouse" && window.matchMedia("(min-width: 981px)").matches) {
        setOpen(true);
      }
    });
    item.addEventListener("focusin", (event) => {
      if (event.target !== button && !item.classList.contains("submenu-closed")) setOpen(true);
    });
    item.addEventListener("focusout", (event) => {
      if (!item.contains(event.relatedTarget)) setOpen(false);
    });
    item.addEventListener("mouseleave", () => {
      if (!item.contains(document.activeElement)) setOpen(false);
    });
    item.addEventListener("keydown", (event) => {
      if (event.key !== "Escape") return;
      setOpen(false, true);
      button.focus();
    });
  });

  document.querySelectorAll("[data-auto-submit]").forEach((field) => {
    field.addEventListener("change", () => field.form?.requestSubmit());
  });

  document.querySelectorAll("[data-navigation-form]").forEach((form) => {
    const target = form.querySelector("[data-navigation-target]");
    const pageFields = form.querySelector("[data-navigation-page-fields]");
    const urlFields = form.querySelector("[data-navigation-url-fields]");
    const noneFields = form.querySelector("[data-navigation-none-fields]");
    const newTab = form.querySelector("[data-navigation-new-tab]");
    if (!target) return;
    const syncTargetFields = () => {
      const type = target.value;
      if (pageFields) pageFields.hidden = type !== "page";
      if (urlFields) urlFields.hidden = type !== "custom_url";
      if (noneFields) noneFields.hidden = type !== "none";
      if (newTab) newTab.hidden = type === "none";
    };
    target.addEventListener("change", syncTargetFields);
    syncTargetFields();
  });

  document.querySelectorAll("[data-color-pair]").forEach((pair) => {
    const picker = pair.querySelector("[data-color-picker]");
    const hex = pair.querySelector("[data-color-hex]");
    if (!picker || !hex) return;
    const isHexColor = (value) => /^#[0-9a-f]{6}$/i.test(value.trim());
    picker.addEventListener("input", () => {
      hex.value = picker.value.toUpperCase();
      hex.dispatchEvent(new Event("input", { bubbles: true }));
    });
    hex.addEventListener("input", () => {
      if (isHexColor(hex.value)) picker.value = hex.value;
    });
  });

  document.querySelectorAll("img[data-fallback-src]").forEach((image) => {
    const applyFallback = () => {
      const fallback = image.dataset.fallbackSrc;
      if (!fallback || image.dataset.fallbackApplied === "true") return;
      image.dataset.fallbackApplied = "true";
      image.src = fallback;
      image.classList.remove("brand-mark-configured");
    };
    image.addEventListener("error", applyFallback);
    if (image.complete && image.naturalWidth === 0) applyFallback();
  });

  document.querySelectorAll("img[data-product-image]").forEach((image) => {
    const applyFallback = () => {
      const illustration = image.closest(".product-illustration");
      illustration?.classList.remove("has-product-image");
      image.remove();
    };
    image.addEventListener("error", applyFallback, { once: true });
    if (image.complete && image.naturalWidth === 0) applyFallback();
  });

  const logoURLInput = document.querySelector("[data-logo-url]");
  const logoPreview = document.querySelector("[data-logo-preview]");
  const logoPreviewStatus = document.querySelector("[data-logo-preview-status]");
  if (logoURLInput && logoPreview) {
    const allowedLogoExtension = /\.(svg|png|jpe?g|webp|gif|ico)$/i;
    const safeLogoURL = (value) => {
      if (!value || (value.startsWith("/") && !value.startsWith("//"))) {
        try {
          return !value || allowedLogoExtension.test(new URL(value || "/", window.location.origin).pathname);
        } catch {
          return false;
        }
      }
      try {
        const parsed = new URL(value);
        return parsed.protocol === "https:" && allowedLogoExtension.test(parsed.pathname);
      } catch {
        return false;
      }
    };
    const syncLogoPreview = () => {
      const value = logoURLInput.value.trim();
      const fallback = logoURLInput.dataset.logoFallback || "/static/img/logo.svg";
      logoPreview.dataset.fallbackApplied = "false";
      if (!value) {
        logoPreview.src = fallback;
        if (logoPreviewStatus) logoPreviewStatus.textContent = "Будет использован встроенный логотип";
        return;
      }
      if (!safeLogoURL(value)) {
        logoPreview.src = fallback;
        if (logoPreviewStatus) logoPreviewStatus.textContent = "Проверьте адрес и формат изображения";
        return;
      }
      logoPreview.src = value;
      if (logoPreviewStatus) logoPreviewStatus.textContent = "Будет использовано указанное изображение";
    };
    logoURLInput.addEventListener("input", syncLogoPreview);
    document.querySelector("[data-logo-clear]")?.addEventListener("click", () => {
      logoURLInput.value = "";
      syncLogoPreview();
      logoURLInput.focus();
    });
    syncLogoPreview();
  }

  const useHomeCardBackgroundFallback = (image) => {
    image.hidden = true;
    const status = document.querySelector("[data-home-card-preview-status]");
    if (status) status.textContent = "Фоновое изображение недоступно; показан выбранный основной цвет.";
  };
  document.querySelectorAll("img[data-home-card-background-image]").forEach((image) => {
    image.addEventListener("error", () => useHomeCardBackgroundFallback(image));
    if (image.getAttribute("src") && image.complete && image.naturalWidth === 0) {
      useHomeCardBackgroundFallback(image);
    }
  });

  const homeCardIconSpriteURL = "/static/img/icons.svg#bus";
  const createHomeCardIconFallback = () => {
    const icon = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    icon.setAttribute("aria-hidden", "true");
    icon.dataset.homeCardIconFallback = "";
    const use = document.createElementNS("http://www.w3.org/2000/svg", "use");
    use.setAttribute("href", homeCardIconSpriteURL);
    icon.append(use);
    return icon;
  };
  const showHomeCardIconFallback = (container) => {
    if (!container) return;
    container.querySelectorAll("[data-home-card-icon-image], [data-home-card-icon-fallback]").forEach((node) => node.remove());
    container.prepend(createHomeCardIconFallback());
  };
  const useHomeCardIconFallback = (image) => {
    showHomeCardIconFallback(image.closest("[data-home-card-icon]"));
    const status = document.querySelector("[data-home-card-preview-status]");
    if (status) status.textContent = "Изображение значка недоступно; показан встроенный автобус.";
  };
  const watchHomeCardIconImage = (image) => {
    image.addEventListener("error", () => useHomeCardIconFallback(image));
    if (image.getAttribute("src") && image.complete && image.naturalWidth === 0) {
      useHomeCardIconFallback(image);
    }
  };
  const showHomeCardCustomIcon = (container, src) => {
    const image = document.createElement("img");
    image.className = "bus-chip-image";
    image.alt = "";
    image.setAttribute("aria-hidden", "true");
    image.dataset.homeCardIconImage = "";
    container.querySelectorAll("[data-home-card-icon-image], [data-home-card-icon-fallback]").forEach((node) => node.remove());
    container.prepend(image);
    watchHomeCardIconImage(image);
    image.src = src;
    if (image.complete && image.naturalWidth === 0) useHomeCardIconFallback(image);
  };
  document.querySelectorAll("img[data-home-card-icon-image]").forEach(watchHomeCardIconImage);

  const homeCardSettings = document.querySelector("[data-home-card-settings]");
  if (homeCardSettings) {
    const previewCard = homeCardSettings.querySelector("[data-home-card-preview-card]");
    const backgroundURL = homeCardSettings.querySelector("[data-home-card-background-url]");
    const backgroundStyle = homeCardSettings.querySelector("[data-home-card-background-style]");
    const backgroundMode = homeCardSettings.querySelector("[data-home-card-background-mode]");
    const backgroundImage = homeCardSettings.querySelector("[data-home-card-background-image]");
    const iconURL = homeCardSettings.querySelector("[data-home-card-icon-url]");
    const icon = homeCardSettings.querySelector("[data-home-card-icon]");
    const previewStylesheet = document.querySelector("[data-home-card-preview-stylesheet]");
    const previewStatus = homeCardSettings.querySelector("[data-home-card-preview-status]");
    const allowedImageExtension = /\.(png|jpe?g|webp|gif)$/i;
    const safeImageURL = (value) => {
      if (!value) return true;
      try {
        const parsed = value.startsWith("/") && !value.startsWith("//")
          ? new URL(value, window.location.origin)
          : new URL(value);
        return (parsed.origin === window.location.origin || parsed.protocol === "https:") &&
          allowedImageExtension.test(parsed.pathname);
      } catch {
        return false;
      }
    };
    const syncRows = () => {
      ["middle", "bottom"].forEach((rowName) => {
        const row = homeCardSettings.querySelector(`[data-home-card-row="${rowName}"]`);
        if (!row) return;
        row.hidden = !Array.from(row.querySelectorAll("[data-home-card-preview-label]"))
          .some((label) => !label.hidden);
      });
    };
    const syncLabels = () => {
      homeCardSettings.querySelectorAll("[data-home-card-label-field]").forEach((field) => {
        const key = field.dataset.homeCardLabelField;
        const enabled = field.querySelector("[data-home-card-label-enabled]");
        const textInput = field.querySelector("[data-home-card-label-text]");
        const preview = homeCardSettings.querySelector(`[data-home-card-preview-label="${key}"]`);
        if (!enabled || !textInput || !preview) return;
        preview.hidden = !enabled.checked;
        preview.textContent = textInput.value;
      });
      syncRows();
    };
    const syncBackground = () => {
      if (!backgroundURL || !backgroundImage || !previewCard) return;
      const value = backgroundURL.value.trim();
      const valid = safeImageURL(value);
      backgroundImage.hidden = !value || !valid;
      if (value && valid) {
        backgroundImage.src = value;
        if (backgroundImage.complete && backgroundImage.naturalWidth === 0) {
          useHomeCardBackgroundFallback(backgroundImage);
        }
      } else {
        backgroundImage.removeAttribute("src");
      }
      backgroundImage.classList.toggle("transport-card-background-cover", backgroundMode?.value !== "contain");
      backgroundImage.classList.toggle("transport-card-background-contain", backgroundMode?.value === "contain");
      if (previewStatus && value && !valid) previewStatus.textContent = "Проверьте адрес и формат фонового изображения.";
    };
    const syncIcon = () => {
      if (!iconURL || !icon) return;
      const value = iconURL.value.trim();
      const valid = safeImageURL(value);
      if (value && valid) {
        const currentImage = icon.querySelector("img[data-home-card-icon-image]");
        if (currentImage?.getAttribute("src") !== value) {
          showHomeCardCustomIcon(icon, value);
        }
      } else {
        showHomeCardIconFallback(icon);
      }
      if (previewStatus && value && !valid) previewStatus.textContent = "Проверьте адрес и формат изображения значка.";
    };
    let stylesheetTimer;
    const syncStylesheet = () => {
      if (!previewStylesheet) return;
      clearTimeout(stylesheetTimer);
      stylesheetTimer = setTimeout(() => {
        const colors = {};
        let valid = true;
        homeCardSettings.querySelectorAll("[data-home-card-style-color]").forEach((input) => {
          const value = input.value.trim().toUpperCase();
          if (!/^#[0-9A-F]{6}$/.test(value)) valid = false;
          colors[input.dataset.homeCardStyleColor] = value;
        });
        if (!valid) {
          if (previewStatus) previewStatus.textContent = "Исправьте цвет в формате #RRGGBB, чтобы обновить предпросмотр.";
          return;
        }
        const query = new URLSearchParams(colors);
        query.set("fill", backgroundStyle?.value || "gradient");
        previewStylesheet.href = `/admin/home-transport-card-preview.css?${query}`;
        if (previewStatus) previewStatus.textContent = "Предпросмотр обновлён по значениям формы. Сохраните настройки, чтобы применить их на сайте.";
      }, 120);
    };
    const resetLabel = (field) => {
      const enabled = field.querySelector("[data-home-card-label-enabled]");
      const textInput = field.querySelector("[data-home-card-label-text]");
      const colorInput = field.querySelector("[data-home-card-style-color]");
      if (!enabled || !textInput || !colorInput) return;
      enabled.checked = field.dataset.homeCardLabelDefaultEnabled === "true";
      textInput.value = field.dataset.homeCardLabelDefaultText || "";
      colorInput.value = field.dataset.homeCardLabelDefaultColor || "";
      const picker = colorInput.closest("[data-color-pair]")?.querySelector("[data-color-picker]");
      if (picker) picker.value = colorInput.value;
    };
    homeCardSettings.querySelectorAll("[data-home-card-label-enabled], [data-home-card-label-text]").forEach((input) => {
      input.addEventListener("input", syncLabels);
      input.addEventListener("change", syncLabels);
    });
    homeCardSettings.querySelectorAll("[data-home-card-style-color]").forEach((input) => input.addEventListener("input", syncStylesheet));
    backgroundStyle?.addEventListener("change", syncStylesheet);
    backgroundURL?.addEventListener("input", syncBackground);
    backgroundMode?.addEventListener("change", syncBackground);
    iconURL?.addEventListener("input", syncIcon);
    homeCardSettings.querySelector("[data-home-card-background-clear]")?.addEventListener("click", () => {
      backgroundURL.value = "";
      syncBackground();
      backgroundURL.focus();
    });
    homeCardSettings.querySelector("[data-home-card-icon-clear]")?.addEventListener("click", () => {
      iconURL.value = "";
      syncIcon();
      iconURL.focus();
    });
    homeCardSettings.querySelectorAll("[data-home-card-label-reset]").forEach((button) => {
      button.addEventListener("click", () => {
        const field = button.closest("[data-home-card-label-field]");
        if (!field) return;
        resetLabel(field);
        syncLabels();
        syncStylesheet();
        field.querySelector("[data-home-card-label-enabled]")?.focus();
      });
    });
    homeCardSettings.querySelector("[data-home-card-label-reset-all]")?.addEventListener("click", (event) => {
      const button = event.currentTarget;
      if (!window.confirm(button.dataset.homeCardLabelResetAllConfirm)) return;
      homeCardSettings.querySelectorAll("[data-home-card-label-field]").forEach(resetLabel);
      syncLabels();
      syncStylesheet();
    });
    syncLabels();
    syncBackground();
    syncIcon();
  }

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
  const maxImageDimension = 4000;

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

    const imageDialog = editor.querySelector('[data-editor-dialog="image"]');
    const imageURL = imageDialog?.querySelector("[data-editor-image-url]");
    const imageSizeMode = imageDialog?.querySelector("[data-editor-image-size-mode]");
    const imagePercentageFields = imageDialog?.querySelector("[data-editor-image-percentage-fields]");
    const imageDimensionFields = imageDialog?.querySelector("[data-editor-image-dimension-fields]");
    const imageSize = imageDialog?.querySelector("[data-editor-image-size]");
    const imageWidth = imageDialog?.querySelector("[data-editor-image-width]");
    const imageHeight = imageDialog?.querySelector("[data-editor-image-height]");
    const imageKeepRatio = imageDialog?.querySelector("[data-editor-image-keep-ratio]");
    const imageNaturalSize = imageDialog?.querySelector("[data-editor-image-natural-size]");
    let naturalImageSize = null;
    let editingImage = null;
    const imageKeepRatioPreferences = new WeakMap();

    const validImageDimension = (value) => {
      if (!/^[0-9]+$/.test(value)) return false;
      const dimension = Number(value);
      return Number.isSafeInteger(dimension) && dimension > 0 && dimension <= maxImageDimension;
    };

    const updateNaturalSizeHint = () => {
      if (!imageNaturalSize) return;
      if (!naturalImageSize) {
        imageNaturalSize.textContent = "Исходные размеры недоступны: ширину и высоту можно указать независимо.";
      } else if (imageKeepRatio?.checked) {
        imageNaturalSize.textContent = `Исходный размер изображения: ${naturalImageSize.width} × ${naturalImageSize.height} px. При изменении одной стороны другая обновляется автоматически.`;
      } else {
        imageNaturalSize.textContent = `Исходный размер изображения: ${naturalImageSize.width} × ${naturalImageSize.height} px. Пропорции можно изменить независимо.`;
      }
    };

    const syncImageSizeMode = () => {
      const percentageMode = imageSizeMode?.value !== "exact";
      if (imagePercentageFields) imagePercentageFields.hidden = !percentageMode;
      if (imageDimensionFields) imageDimensionFields.hidden = percentageMode;
      if (imageSize) imageSize.disabled = !percentageMode;
      if (imageWidth) imageWidth.disabled = percentageMode;
      if (imageHeight) imageHeight.disabled = percentageMode;
      if (imageKeepRatio) imageKeepRatio.disabled = percentageMode;
    };

    const syncLockedDimension = (changed) => {
      if (!imageKeepRatio?.checked || !naturalImageSize) return;
      const source = changed === "width" ? imageWidth : imageHeight;
      const target = changed === "width" ? imageHeight : imageWidth;
      if (!source || !target || !validImageDimension(source.value)) return;
      const ratio = changed === "width"
        ? naturalImageSize.height / naturalImageSize.width
        : naturalImageSize.width / naturalImageSize.height;
      const dimension = String(Math.round(Number(source.value) * ratio));
      if (validImageDimension(dimension)) target.value = dimension;
    };

    const loadNaturalImageSize = () => {
      const url = imageURL?.value.trim() || "";
      naturalImageSize = null;
      updateNaturalSizeHint();
      if (!safeEditorURL(url, true)) return;
      const probe = new Image();
      probe.addEventListener("load", () => {
        if (imageURL?.value.trim() !== url || !probe.naturalWidth || !probe.naturalHeight) return;
        naturalImageSize = { width: probe.naturalWidth, height: probe.naturalHeight };
        updateNaturalSizeHint();
        if (imageKeepRatio?.checked) {
          if (imageWidth?.value && !imageHeight?.value) syncLockedDimension("width");
          if (imageHeight?.value && !imageWidth?.value) syncLockedDimension("height");
        }
      });
      probe.src = url;
    };

    const resetImageDialog = () => {
      const alt = imageDialog?.querySelector("[data-editor-image-alt]");
      if (imageURL) imageURL.value = "";
      if (alt) alt.value = "";
      if (imageSizeMode) imageSizeMode.value = "percentage";
      if (imageSize) imageSize.value = "100";
      if (imageWidth) imageWidth.value = "";
      if (imageHeight) imageHeight.value = "";
      if (imageKeepRatio) imageKeepRatio.checked = true;
      naturalImageSize = null;
      editingImage = null;
      updateNaturalSizeHint();
      syncImageSizeMode();
    };

    const populateImageDialog = (image) => {
      editingImage = image;
      if (imageURL) imageURL.value = image.getAttribute("src") || "";
      const alt = imageDialog?.querySelector("[data-editor-image-alt]");
      if (alt) alt.value = image.getAttribute("alt") || "";
      const percentage = image.dataset.size || "";
      const width = image.getAttribute("width") || "";
      const height = image.getAttribute("height") || "";
      if (imageSizeMode) imageSizeMode.value = percentage && imageSizes.has(percentage) ? "percentage" : "exact";
      if (imageSize) imageSize.value = percentage && imageSizes.has(percentage) ? percentage : "100";
      if (imageWidth) imageWidth.value = validImageDimension(width) ? width : "";
      if (imageHeight) imageHeight.value = validImageDimension(height) ? height : "";
      if (imageKeepRatio) imageKeepRatio.checked = imageKeepRatioPreferences.get(image) ?? true;
      naturalImageSize = null;
      updateNaturalSizeHint();
      syncImageSizeMode();
      loadNaturalImageSize();
    };

    const selectedImage = () => {
      const selection = window.getSelection();
      if (!selection || !selection.rangeCount) return null;
      const range = selection.getRangeAt(0);
      const images = [...surface.querySelectorAll("img")].filter((image) => range.intersectsNode(image));
      return images.length === 1 ? images[0] : null;
    };

    imageSizeMode?.addEventListener("change", syncImageSizeMode);
    imageURL?.addEventListener("change", loadNaturalImageSize);
    imageWidth?.addEventListener("input", () => syncLockedDimension("width"));
    imageHeight?.addEventListener("input", () => syncLockedDimension("height"));
    imageKeepRatio?.addEventListener("change", () => {
      if (editingImage) imageKeepRatioPreferences.set(editingImage, imageKeepRatio.checked);
      updateNaturalSizeHint();
    });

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
        const image = selectedImage();
        if (image) populateImageDialog(image);
        else resetImageDialog();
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
      dialog.addEventListener("keydown", (event) => {
        if (event.key !== "Enter") return;
        event.preventDefault();
        dialog.querySelector("[data-editor-link-submit], [data-editor-image-submit]")?.click();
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
      const url = imageURL?.value.trim() || "";
      const alt = dialog?.querySelector("[data-editor-image-alt]")?.value.trim() || "";
      if (!dialog) return;
      if (!safeEditorURL(url, true)) {
        setDialogError(dialog, "Укажите HTTPS-адрес или внутренний путь к изображению.");
        return;
      }
      const image = editingImage && surface.contains(editingImage) ? editingImage : document.createElement("img");
      image.src = url;
      image.alt = alt;
      if (imageSizeMode?.value === "exact") {
        const width = imageWidth?.value.trim() || "";
        const height = imageHeight?.value.trim() || "";
        if ((!width && !height) || (width && !validImageDimension(width)) || (height && !validImageDimension(height))) {
          setDialogError(dialog, "Укажите ширину или высоту целым числом от 1 до 4000 пикселей.");
          return;
        }
        image.removeAttribute("data-size");
        image.removeAttribute("width");
        image.removeAttribute("height");
        if (width) image.setAttribute("width", width);
        if (height) image.setAttribute("height", height);
      } else {
        const size = imageSize?.value || "";
        if (!imageSizes.has(size)) {
          setDialogError(dialog, "Выберите размер изображения.");
          return;
        }
        image.removeAttribute("width");
        image.removeAttribute("height");
        image.dataset.size = size;
      }
      if (image === editingImage) {
        sync();
        editingImage = null;
      } else {
        insertNode(image);
      }
      closeDialog(dialog);
    });
    surface.addEventListener("click", (event) => {
      if (event.target instanceof HTMLImageElement) {
        editingImage = event.target;
        const range = document.createRange();
        range.selectNode(editingImage);
        const selection = window.getSelection();
        selection?.removeAllRanges();
        selection?.addRange(range);
        savedRange = range.cloneRange();
      } else {
        editingImage = null;
      }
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

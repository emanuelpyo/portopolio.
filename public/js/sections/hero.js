function initLanyardFallback() {
  const stage = document.querySelector(".hero__stage");
  const mount = stage?.querySelector("[data-lanyard-root]");
  if (!stage || !mount) return () => {};

  const hasCanvas = () => Boolean(mount.querySelector(".lanyard-canvas"));
  const revealLanyard = () => {
    if (!hasCanvas()) return false;
    stage.classList.add("is-lanyard-ready");
    return true;
  };

  if (revealLanyard()) return () => {};

  const observer = new MutationObserver(() => {
    if (!revealLanyard()) return;
    observer.disconnect();
  });

  observer.observe(mount, { childList: true, subtree: true });
  return () => observer.disconnect();
}

function initLanyard() {
  const mount = document.querySelector("[data-lanyard-root]");
  if (!mount) return;

  const stopObserving = initLanyardFallback();
  import("/public/js/vendor/lanyard.js").catch((error) => {
    stopObserving();
    console.error("Failed to load lanyard", error);
  });
}

function initAbout() {
  const dialog = document.querySelector("[data-about]");
  if (!dialog) return;

  const openBtn = document.querySelector("[data-about-open]");
  const closers = dialog.querySelectorAll("[data-about-close]");
  const reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)");
  const background = Array.from(dialog.parentElement?.children ?? []).filter(
    (el) => el !== dialog,
  );
  let lastFocus = null;
  let closeTimer = 0;

  const setBackgroundInert = (value) => {
    background.forEach((el) => {
      el.inert = value;
    });
  };

  const finishClose = () => {
    dialog.hidden = true;
    dialog.classList.remove("closing");
    document.body.style.overflow = "";
    setBackgroundInert(false);
    openBtn?.setAttribute("aria-expanded", "false");
    if (lastFocus instanceof HTMLElement) lastFocus.focus({ preventScroll: true });
  };

  const open = () => {
    if (!dialog.hidden) return;
    window.clearTimeout(closeTimer);
    lastFocus = document.activeElement;
    dialog.classList.remove("closing");
    dialog.hidden = false;
    document.body.style.overflow = "hidden";
    setBackgroundInert(true);
    openBtn?.setAttribute("aria-expanded", "true");
    const closeBtn = dialog.querySelector(".about__close");
    closeBtn?.focus({ preventScroll: true });
  };

  const close = () => {
    if (dialog.hidden || dialog.classList.contains("closing")) return;
    if (reduceMotion.matches) {
      finishClose();
      return;
    }
    dialog.classList.add("closing");
    closeTimer = window.setTimeout(finishClose, 260);
  };

  openBtn?.addEventListener("click", open);
  closers.forEach((el) => el.addEventListener("click", close));

  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape" && !dialog.hidden) close();
  });

  dialog.addEventListener("keydown", (e) => {
    if (e.key !== "Tab" || dialog.hidden) return;
    const focusable = dialog.querySelectorAll("button, a[href], [tabindex]:not([tabindex='-1'])");
    if (!focusable.length) return;
    const first = focusable[0];
    const lastEl = focusable[focusable.length - 1];
    if (e.shiftKey && document.activeElement === first) {
      e.preventDefault();
      lastEl.focus();
    } else if (!e.shiftKey && document.activeElement === lastEl) {
      e.preventDefault();
      first.focus();
    }
  });
}

initLanyard();
initAbout();

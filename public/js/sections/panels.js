const clamp = (value, min, max) => Math.min(max, Math.max(min, value));

const MOBILE_QUERY = "(max-width: 640px)";
const MOBILE_HORIZONTAL_STOP_PROGRESS = 0.82;
const FINAL_SCALE = 0.66;
const DRAG_THRESHOLD = 10;

function initPanels() {
  const section = document.querySelector("[data-panels]");
  const track = document.querySelector("[data-panels-track]");
  const slots = document.querySelectorAll(".panel-slot");
  const panels = document.querySelectorAll(".panel");
  const row = document.querySelector("[data-panel-row]");

  if (!section || !track || !slots.length || !panels.length) return;
  if (slots.length !== panels.length) return;

  const reduce = window.matchMedia("(prefers-reduced-motion: reduce)");
  if (reduce.matches) return;

  const mobileLayout = window.matchMedia(MOBILE_QUERY);

  let stopProgress = MOBILE_HORIZONTAL_STOP_PROGRESS;
  let sectionTop = 0;
  let sectionHeight = 0;
  let viewport = 0;
  let travel = 0;
  let wordWidth = 0;

  let raf = 0;
  let lastScroll = 0;
  let textX = 0;
  let velocity = 0;
  let manualOffset = 0;

  // Measure card 4 without transforms so sticky/scroll state does not skew travel.
  const getLastCardCenterX = () => {
    const previousTrackTransform = track.style.transform;
    const previousSlotTransforms = Array.from(slots).map(
      (slot) => slot.style.transform,
    );

    track.style.transform = "none";
    slots.forEach((slot) => {
      slot.style.transform = "none";
    });

    const lastSlot = slots[slots.length - 1];
    const rect = lastSlot.getBoundingClientRect();
    const center = rect.left + rect.width / 2;

    track.style.transform = previousTrackTransform;
    slots.forEach((slot, index) => {
      slot.style.transform = previousSlotTransforms[index];
    });

    return center;
  };

  const getProgressState = () => {
    const scrollY = window.scrollY;
    const progress = clamp(
      (scrollY - sectionTop) / Math.max(1, sectionHeight - viewport),
      0,
      1,
    );
    const animationProgress = clamp(progress / stopProgress, 0, 1);
    const baseShift = animationProgress * travel;

    return {
      scrollY,
      animationProgress,
      baseShift,
      minManual: -baseShift,
      maxManual: travel - baseShift,
    };
  };

  const clampManualOffset = (value, state) =>
    Math.max(state.minManual, Math.min(state.maxManual, value));

  const update = (force) => {
    const state = getProgressState();
    const delta = state.scrollY - lastScroll;

    lastScroll = state.scrollY;
    velocity += (delta - velocity) * 0.12;

    const scale = 1 - state.animationProgress * (1 - FINAL_SCALE);
    manualOffset = clampManualOffset(manualOffset, state);

    const shift = clamp(state.baseShift + manualOffset, 0, travel);
    track.style.transform = `translate3d(${-shift}px, 0, 0)`;

    let compensation = 0;
    slots.forEach((slot, index) => {
      slot.style.transform = `translate3d(${-compensation}px, 0, 0) scale(${scale})`;

      if (index < slots.length - 1) {
        compensation += (1 - scale) * slot.offsetWidth;
      }
    });

    if (row && !force && Math.abs(velocity) > 0.01) {
      textX -= velocity * 0.9;

      if (wordWidth > 0) {
        const span = wordWidth * 2;
        textX = (((textX % span) + span) % span) - span;
      }

      row.style.transform = `translate3d(${textX.toFixed(2)}px, 0, 0)`;
    }
  };

  const tick = () => {
    raf = 0;
    update(false);

    if (Math.abs(velocity) > 0.05) {
      raf = requestAnimationFrame(tick);
    }
  };

  const onScroll = () => {
    if (raf) return;
    raf = requestAnimationFrame(tick);
  };

  let drag = null;
  let suppressClick = false;

  const endDrag = (event) => {
    if (!drag || event.pointerId !== drag.id) return;

    if (drag.moved) {
      suppressClick = true;
      window.setTimeout(() => {
        suppressClick = false;
      }, 0);
      if (track.hasPointerCapture?.(event.pointerId)) {
        track.releasePointerCapture(event.pointerId);
      }
    }
    drag = null;
  };

  const onPointerDown = (event) => {
    if (!mobileLayout.matches || event.pointerType === "mouse" || !event.isPrimary) {
      return;
    }

    const state = getProgressState();
    manualOffset = clampManualOffset(manualOffset, state);
    drag = {
      id: event.pointerId,
      startX: event.clientX,
      startY: event.clientY,
      startOffset: manualOffset,
      moved: false,
    };
  };

  const onPointerMove = (event) => {
    if (!drag || event.pointerId !== drag.id) return;
    if (!mobileLayout.matches) {
      drag = null;
      return;
    }

    const dx = event.clientX - drag.startX;
    const dy = event.clientY - drag.startY;
    if (!drag.moved) {
      if (Math.abs(dy) > Math.abs(dx) && Math.abs(dy) >= DRAG_THRESHOLD) {
        drag = null;
        return;
      }
      if (Math.abs(dx) < DRAG_THRESHOLD) return;
      drag.moved = true;
      track.setPointerCapture?.(event.pointerId);
    }

    event.preventDefault();
    const state = getProgressState();
    manualOffset = clampManualOffset(drag.startOffset - dx, state);
    update(true);
  };

  const onClick = (event) => {
    if (!suppressClick) return;
    suppressClick = false;
    event.preventDefault();
    event.stopPropagation();
  };

  track.addEventListener("pointerdown", onPointerDown);
  track.addEventListener("pointermove", onPointerMove);
  track.addEventListener("pointerup", endDrag);
  track.addEventListener("pointercancel", endDrag);
  track.addEventListener("lostpointercapture", endDrag);
  track.addEventListener("click", onClick, true);

  const measure = () => {
    const rect = section.getBoundingClientRect();

    sectionTop = rect.top + window.scrollY;
    sectionHeight = section.offsetHeight;
    viewport = window.innerHeight;
    wordWidth = row
      ? row.firstElementChild?.getBoundingClientRect().width || 0
      : 0;

    const lastCardCenter = getLastCardCenterX();
    let finalCompensation = 0;

    for (let i = 0; i < slots.length - 1; i++) {
      finalCompensation += (1 - FINAL_SCALE) * slots[i].offsetWidth;
    }

    if (mobileLayout.matches) {
      travel = Math.max(0, track.scrollWidth - viewport);
      stopProgress = MOBILE_HORIZONTAL_STOP_PROGRESS;
    } else {
      const viewportCenter = document.documentElement.clientWidth / 2;
      travel = Math.max(0, lastCardCenter - finalCompensation - viewportCenter);
      stopProgress = 1;
    }

    lastScroll = window.scrollY;
    velocity = 0;
    manualOffset = 0;
    drag = null;
    update(true);
  };

  const onResize = () => {
    if (raf) {
      cancelAnimationFrame(raf);
      raf = 0;
    }
    measure();
  };

  window.addEventListener("scroll", onScroll, { passive: true });
  window.addEventListener("resize", onResize);
  reduce.addEventListener("change", onResize);

  if ("ResizeObserver" in window) {
    const observer = new ResizeObserver(onResize);
    observer.observe(section);
  }

  measure();
}

initPanels();

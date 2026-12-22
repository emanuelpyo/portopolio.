import { createRoot } from "react-dom/client";
import Lanyard from "./Lanyard.jsx";

const BASE_SIZE = 0.48;

function getFrameSettings(el) {
  const hero = el.closest(".hero");
  const top = hero?.querySelector(".hero__top");
  const isMobile = window.matchMedia("(max-width: 700px)").matches;

  if (!isMobile || !hero) {
    return { size: BASE_SIZE, offsetY: 0 };
  }

  const heroHeight = hero.clientHeight;
  if (!heroHeight) return { size: BASE_SIZE, offsetY: 0 };

  const stageHeight = top
    ? Math.max(1, top.offsetTop - 8)
    : hero.clientHeight;
  const extraHeight = Math.max(0, heroHeight - stageHeight);

  return {
    size: BASE_SIZE * (stageHeight / heroHeight),
    offsetY: (extraHeight * 0.375) / heroHeight,
  };
}

function mount(el) {
  const root = createRoot(el);

  const render = () => {
    const frame = getFrameSettings(el);

    root.render(
      <Lanyard
        frontImage="/public/images/profile/Lanyard_depan.webp"
        backImage="/public/images/profile/Lanyard_belakang.webp"
        cardColor="#ffffff"
        orientation="portrait"
        finish="glossy"
        cornerRadius={0.3}
        size={frame.size}
        offsetY={frame.offsetY}
        anchor="center"
        strapLength={0.85}
        strapColor="#111111"
        strapWidth={0.52}
        metal="silver"
        gravity={1}
        damping={0.8}
        elasticity={0.2}
        breeze={0.15}
        interactive
        intro
      />,
    );
  };

  render();

  let resizeFrame = 0;
  window.addEventListener("resize", () => {
    cancelAnimationFrame(resizeFrame);
    resizeFrame = requestAnimationFrame(render);
  });

  el.dataset.mounted = "true";
}

document.querySelectorAll("[data-lanyard-root]").forEach(mount);

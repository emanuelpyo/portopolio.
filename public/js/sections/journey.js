const page = document.querySelector(".journey-page, .projects-page");
const items = page ? [...page.querySelectorAll("[data-reveal]")] : [];

if (items.length && "IntersectionObserver" in window) {
  const reduceMotion = window.matchMedia(
    "(prefers-reduced-motion: reduce)",
  ).matches;

  if (reduceMotion) {
    items.forEach((item) => item.classList.add("is-visible"));
  } else {
    const observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (!entry.isIntersecting) continue;
          entry.target.classList.add("is-visible");
          observer.unobserve(entry.target);
        }
      },
      { rootMargin: "0px 0px -8% 0px", threshold: 0.08 },
    );
    items.forEach((item) => observer.observe(item));
  }
} else {
  items.forEach((item) => item.classList.add("is-visible"));
}

const railLinks = page ? [...page.querySelectorAll(".lawkey-rail a")] : [];

if (railLinks.length && "IntersectionObserver" in window) {
  const sections = railLinks
    .map((link) => page.querySelector(link.getAttribute("href")))
    .filter(Boolean);

  const railObserver = new IntersectionObserver(
    (entries) => {
      for (const entry of entries) {
        if (!entry.isIntersecting) continue;
        const hash = `#${entry.target.id}`;
        railLinks.forEach((link) => {
          link.classList.toggle(
            "is-active",
            link.getAttribute("href") === hash,
          );
        });
      }
    },
    { rootMargin: "-40% 0px -50% 0px" },
  );

  sections.forEach((section) => railObserver.observe(section));
}

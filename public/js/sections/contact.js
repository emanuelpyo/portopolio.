const EMAIL = "deryl@lawkey.id";

function initContact() {
  const button = document.querySelector("[data-contact-copy]");
  const track = document.querySelector("[data-contact-track]");
  const feedback = document.querySelector("[data-contact-feedback]");
  const status = document.querySelector("[data-contact-status]");
  if (!button || !track) return;

  const reduce = window.matchMedia("(prefers-reduced-motion: reduce)");
  let busy = false;
  let timer = 0;

  const reset = () => {
    track.classList.remove("is-copied");
    busy = false;
    timer = 0;
  };

  const showFeedback = (message) => {
    if (feedback) feedback.textContent = message;
    track.classList.add("is-copied");
    timer = window.setTimeout(reset, reduce.matches ? 1600 : 1900);
  };

  button.addEventListener("click", async () => {
    if (busy) return;
    busy = true;
    try {
      await navigator.clipboard.writeText(EMAIL);
    } catch {
      showFeedback("Copy failed");
      if (status) status.textContent = "Copy failed";
      return;
    }
    showFeedback("Copied");
    if (status) status.textContent = "Email copied";
  });
}

initContact();

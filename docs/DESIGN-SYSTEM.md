# Design System

Editorial direction modeled on the Sam Cheng portfolio: white page, serif type, oversized background word, one hanging physical object.

## Color tokens

Defined in `public/css/base/variables.css`.

| Token | Value | Status |
|---|---|---|
| `--color-bg` | `#ffffff` | page white |
| `--color-fg` | `#111111` | ink |
| `--color-muted` | `#6a6a6a` | secondary text |
| `--color-hairline` | `rgba(17,17,17,0.12)` | dividers |
| `--color-accent` | `#2f5fa8` | About panel right border and link hover |
| `--color-badge` | `#ffffff` | badge face |
| `--color-surface` | `#f4f5f7` | panels section background |
| `--color-card` | `#ffffff` | panel cards |
| `--color-card-muted` | `#e9ebef` | image panel background |
| `--color-panel-ink` | `#111111` | ink on light panels |
| `--color-accent-panel` | `#ffff05` | MAKE cover background |
| `--color-accent-panel-ink` | `#000000` | ink on MAKE cover |
| `--color-overlay` | `rgba(17,17,17,0.28)` | About drawer overlay |
| `--color-linkedin` / `--color-linkedin-hover` | `#0a66c2` / `#0857a6` | footer LinkedIn pill |
| `--color-email` / `--color-email-hover` | `#c2410c` / `#a5360a` | footer email pill |
| `--color-ink-strong` | `#000000` | footer pill hover |

Palette is white + ink + one restrained accent, with functional panel/footer colors kept in tokens.

## Typography

| Item | Value | Status |
|---|---|---|
| body / display | Iowan Old Style, Palatino, Georgia, Times New Roman, serif (`--font-serif`) | serif editorial; no webfont dependency |
| sans | Helvetica Neue, Helvetica, Arial, system-ui, sans-serif (`--font-sans`) | panel UI and footer pills |
| mono | not used | |
| type scale | `--step-0` to `--step-3` (fluid `clamp`) | in variables |

A self-hosted serif can replace the system stack later; `--font-serif` is the single token to change.

## Spacing

`--space-1` to `--space-6`.

## Layout

- Hero fills `100dvh` on desktop, reflows with the lanyard on top on tablet/mobile.
- Background word `Aut Viam Inveniam Aut Faciam` sits behind the hero content, hidden on narrow screens.
- Top row: intro left, descriptor right.
- Lanyard stage is centered; the WebP fallback card shows until the WebGL canvas mounts.
- Panels use a 260vh scroll-driven horizontal track with sticky viewport; mobile (`max-width: 640px`) uses pointer drag and shorter travel.

## Breakpoints

- `1024px`: hero intro width adjustments; About panel becomes 50vw desktop drawer at `min-width: 1025px`.
- `900px`: tablet/mobile layout — hero stacks, stage moves on top, footer becomes one column, About panel becomes bottom sheet.
- `640px`: panel mobile layout and touch drag behavior (JS matches `max-width: 640px`).
- `600px`: hero background word hidden, descriptor spacing tightened.
- `480px`: hero stage height and intro size adjustments.

## Components

- Lanyard: React + Three.js source in `src/lanyard/`, built to `public/js/vendor/lanyard.js`; loaded dynamically only when `[data-lanyard-root]` exists. CSS/JS fallback stays until `.lanyard-canvas` appears.
- About panel: fixed left drawer with overlay, close button, Escape and overlay close, focus trap, `aria-expanded` on trigger, and `inert` on background content while open.
- Contact panel: copy-to-clipboard button with `Copied`/`Copy failed` feedback and live region status; `mailto:` fallback without JavaScript.
- Footer: inline LinkedIn and email pills with accessible new-tab hints.
- `.sr-only` helper lives in `public/css/base/accessibility.css`.

## Animation principles

- Entrance drop, damped pendulum swing, drag to swing, settles to rest. Purpose: the badge reads as a physical hanging object.
- Panels respond to scroll, drag (touch/pen on mobile), and marquee inertia; reduced motion disables transforms and stacks panels.
- `prefers-reduced-motion`: no drop, no swing, no panel slide, About closes without delay, contact label transition removed.

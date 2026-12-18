# Asset Manifest

Central inventory of required and available assets. Update this table as each section is implemented.

Status values: `Not provided`, `Pending`, `Available`, `Available (optimized)`.

## Existing assets

| Asset | Used by | Directory | Size / dimensions | Notes |
|---|---|---|---|---|
| `Lanyard_depan.webp` | Hero fallback, Lanyard front | `public/images/profile/` | ~282 KB, 800x1132 | optimized from `Lanyard_depan.png` (7.7 MB, 1414x2000); original kept |
| `Lanyard_belakang.webp` | Lanyard back | `public/images/profile/` | ~241 KB, 800x1132 | optimized from `Lanyard_belakang.png` (6.8 MB, 1414x2000); original kept |
| `About.webp` | About portrait | `public/images/profile/` | ~68 KB, 1200x800 | optimized from `About.png` (13 MB, 4160x2772); original kept |
| `About2.jpg` | Open Graph / Twitter image | `public/images/profile/` | ~261 KB, 1280x720 | JPEG derived from `About2.png` (1.8 MB); original kept |
| `card2.png` | Journey panel image | `public/images/background/` | ~30 KB, 1366x768 | existing, has width/height attributes |
| `favicon.svg` | Site favicon | `public/images/icons/` | ~303 B | existing |
| `footer_ikon.png` | Footer reference icon | `public/images/icons/` | ~285 KB, 672x920 | existing |
| `About1.png` | Unused profile image | `public/images/profile/` | ~936 KB, 1179x663 | existing, kept |
| `profile-portrait-placeholder.svg` | Fallback placeholder | `public/images/profile/` | ~308 B | existing |
| `public/reference/**` | Design references | `public/reference/` | — | tracked reference files; blocked from HTTP serving, kept on disk |

## Required assets not yet provided

| Asset ID | Section | Asset Description | Expected Filename | Directory | Status | Notes |
|---|---|---|---|---|---|---|
| project-thumb-01 | Projects | Project thumbnail, first project | project-01-thumb.webp | public/images/projects/ | Not provided | 16:10 ratio |
| project-thumb-02 | Projects | Project thumbnail, second project | project-02-thumb.webp | public/images/projects/ | Not provided | 16:10 ratio |
| project-detail-01 | Projects | Project detail screenshot | project-01-detail-01.webp | public/images/projects/ | Not provided | add per project |
| experience-photo-01 | Experience | Work or internship photo | experience-01.webp | public/images/experience/ | Not provided | |
| education-photo-01 | Education | Education related photo | education-01.webp | public/images/education/ | Not provided | |
| graduation-photo-01 | Education | Graduation photo | graduation-01.webp | public/images/education/ | Not provided | |
| company-logo-01 | Experience | Company logo | company-01.svg | public/images/companies/ | Not provided | SVG preferred |
| background-texture | Global | Background texture | texture-01.webp | public/images/background/ | Not provided | optional |
| icon-set | Global | Custom icons | icon-name.svg | public/images/icons/ | Not provided | add as needed |
| cv-document | Contact | CV / resume PDF | cv.pdf | public/documents/cv/ | Not provided | |
| custom-font-body | Global | Self-hosted body font | font-body.woff2 | public/fonts/ | Not provided | face TBD |
| custom-font-display | Global | Self-hosted display font | font-display.woff2 | public/fonts/ | Not provided | face TBD |

## Build output

| Asset | Source | Notes |
|---|---|---|
| `public/js/vendor/lanyard.js` | `src/lanyard/entry.jsx` | ~825 KB, built with `npm run build:lanyard`; dynamically imported only when `[data-lanyard-root]` exists |
| `public/js/vendor/lanyard.css` | `src/lanyard/` | ~121 B |

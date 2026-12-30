# Web Gallery of Art — press kit

**One line:** Web Gallery of Art (WGA) is an open-source web collection of European art from the 3rd century to the early 20th, rebuilt as a modern, responsive web application.

## Boilerplate

### Short

The Web Gallery of Art is an online collection of European paintings, sculpture and architecture from the 3rd century to the early 20th. It brings artworks together with artist biographies, commentaries, side-by-side comparison and period music.

### Long

The Web Gallery of Art, created by Emil Krén and Daniel Marx, is an online collection of European art from the 3rd century to the early 20th. Visitors can browse artists and artworks, filter by school, period, form and technique, and read biographies and commentaries. A timeline sets the collection against art periods, and Dual Mode opens two independent windows to compare works side by side. Guided tours, visitor itineraries, a study board, a glossary of art terms, digital postcards and period music round out the experience.

The current application replaces three decades of technical debt on the original site with a modern, responsive and user-friendly experience built on the same content. It is a single Go application on PocketBase, with server-rendered Templ pages and htmx, and its source is published on GitHub under the Apache 2.0 licence.

## Key facts

| Fact            | Detail                                                                                                                                                                                                         |
| --------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Name            | Web Gallery of Art (WGA)                                                                                                                                                                                       |
| Scope           | European art, 3rd century to early 20th: paintings, sculpture and architecture                                                                                                                                 |
| Created by      | Emil Krén and Daniel Marx                                                                                                                                                                                      |
| Collection size | 52,866 reproductions, 5,829 artists and 26 schools in the dataset used for these screenshots                                                                                                                   |
| Features        | Artist and artwork browsing with filters, timeline, Dual Mode comparison, guided tours, itineraries, study board, glossary, postcards, guestbook, period music, keyboard navigation, light and dark appearance |
| Technology      | Go 1.27 and PocketBase (SQLite), Templ, htmx, Tailwind CSS, Bun                                                                                                                                                |
| Licence         | Apache License 2.0 (source code)                                                                                                                                                                               |
| Source          | https://github.com/blackfyre/wga                                                                                                                                                                               |
| Social          | Mastodon: https://mastodon.social/@webgalleryofart · Reddit: https://www.reddit.com/r/web_gallery_of_art/                                                                                                      |

## Brand

The visual identity follows the application theme in `resources/css/style.pcss`: a warm "bone" paper ground, near-black ink, one deep navy accent and 1 px ink rules. Labels and navigation use a monospaced face in capitals with wide letter-spacing. Headings and body text use the system sans-serif stack.

### Colours

| Role                                  | Light theme | Dark theme | Use                              |
| ------------------------------------- | ----------- | ---------- | -------------------------------- |
| Background (`--wga-bg`)               | `#F4F2ED`   | `#1A1814`  | Page ground                      |
| Surface (`--wga-surface`)             | `#FBFAF7`   | `#211F1A`  | Raised panels                    |
| Fill (`--wga-fill`)                   | `#E4E0D7`   | `#302D26`  | Image mats, placeholders         |
| Ink (`--wga-ink`)                     | `#1C1C1A`   | `#EDEAE1`  | Rules, headings                  |
| Text (`--wga-text`)                   | `#2A2822`   | `#DCD8CD`  | Body copy                        |
| Muted (`--wga-muted`)                 | `#5F5A54`   | `#A49E90`  | Secondary labels                 |
| Accent (`--wga-accent`)               | `#003366`   | `#8FB6DE`  | Links, active navigation         |
| Accent background (`--wga-accent-bg`) | `#003366`   | `#2E5A8C`  | Logo tile, primary buttons       |
| Inverse foreground (`--wga-inv-fg`)   | `#F4F2ED`   | `#F1EEE6`  | Text on accent and inverse fills |

### Typography

| Role                  | Stack in the application                                             | Press-kit artwork                                        |
| --------------------- | -------------------------------------------------------------------- | -------------------------------------------------------- |
| Headings and body     | `-apple-system, "Helvetica Neue", Arial, sans-serif`                 | Liberation Sans (outlined), metric-compatible with Arial |
| Labels and navigation | `ui-monospace, "SF Mono", Menlo, monospace`, capitals, wide tracking | Liberation Mono (outlined)                               |

### Logo mark

The mark is the application's navy "WGA" tile, redrawn as squared monospace letterforms so that it stays sharp at every size. Text in the lockups and cards is converted to outlines, so the SVG files render the same without the fonts installed.

- Keep clear space of at least one quarter of the tile width on every side.
- Do not recolour the mark outside the variants in this kit, stretch it or add effects.
- Use the tile (`wga-mark.svg`) wherever possible. Use the glyph-only and monochrome variants only where a filled tile is not possible.

## File index

All raster files are PNG. SVG files are the editable sources.

### `icons/`

| File                                           | Size                      | Intended use                                                                           |
| ---------------------------------------------- | ------------------------- | -------------------------------------------------------------------------------------- |
| `wga-mark.svg`                                 | 512 × 512 viewBox         | Primary app icon and logo mark (navy tile, bone letters); master source                |
| `wga-mark-1024.png`                            | 1024 × 1024               | App-store and high-resolution icon                                                     |
| `wga-mark-512.png`                             | 512 × 512                 | PWA icon, large avatar                                                                 |
| `wga-mark-192.png`                             | 192 × 192                 | Android and PWA home-screen icon                                                       |
| `wga-mark-180.png`                             | 180 × 180                 | Apple touch icon                                                                       |
| `wga-favicon-32.svg` / `.png`                  | 32 × 32                   | Browser favicon, pixel-aligned                                                         |
| `wga-favicon-16.svg` / `.png`                  | 16 × 16                   | Browser favicon, pixel-aligned                                                         |
| `wga-mark-dark.svg` / `wga-mark-dark-1024.png` | 512 viewBox / 1024 × 1024 | Mark for dark backgrounds (dark-theme accent tile `#2E5A8C`)                           |
| `wga-mark-mono-black.svg` / `-1024.png`        | 512 viewBox / 1024 × 1024 | Monochrome letters, transparent background; one-colour print, engraving, stamps        |
| `wga-mark-mono-white.svg` / `-1024.png`        | 512 viewBox / 1024 × 1024 | Monochrome white letters, transparent background; reversed out of photos or dark fills |
| `wga-mark-glyphs-on-light.svg` / `-1024.png`   | 512 viewBox / 1024 × 1024 | Navy letters without the tile, for light backgrounds                                   |
| `wga-mark-glyphs-on-dark.svg` / `-1024.png`    | 512 viewBox / 1024 × 1024 | Bone letters without the tile, for dark backgrounds                                    |
| `wga-lockup-on-light.svg` / `.png`             | 738 × 160 / 2214 × 480    | Horizontal logo with name, transparent background, for light backgrounds               |
| `wga-lockup-on-dark.svg` / `.png`              | 738 × 160 / 2214 × 480    | Horizontal logo with name, transparent background, for dark backgrounds                |
| `wga-lockup-mono-black.svg` / `.png`           | 738 × 160 / 2214 × 480    | One-colour horizontal logo                                                             |

### `images/`

| File                       | Size        | Intended use                                          |
| -------------------------- | ----------- | ----------------------------------------------------- |
| `wga-og-card-1200x630.png` | 1200 × 630  | Open Graph and social-sharing card                    |
| `wga-og-card-1200x630.svg` | 1200 × 630  | Editable source of the card (screenshot embedded)     |
| `wga-hero-2400x1260.png`   | 2400 × 1260 | Wide hero or banner for articles, slides and listings |
| `wga-hero-2400x1260.svg`   | 2400 × 1260 | Editable source of the hero (screenshots embedded)    |

### `screenshots/`

| File                       | Size       | Shows                                                                                           |
| -------------------------- | ---------- | ----------------------------------------------------------------------------------------------- |
| `01-home-desktop.png`      | 1440 × 900 | Landing page with the work of the day and collection figures                                    |
| `02-artwork-desktop.png`   | 1440 × 900 | Artwork page: Sandro Botticelli, _Primavera_, with postcard, itinerary, study board and palette |
| `03-dual-mode-desktop.png` | 1440 × 900 | Dual Mode comparing two works by Johannes Vermeer side by side                                  |
| `04-artwork-mobile.png`    | 390 × 844  | Artwork page on a phone: Johannes Vermeer, _Girl with a Pearl Earring_                          |

The screenshots are captures of the running application in its light theme.

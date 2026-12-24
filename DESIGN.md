---
name: LRC Translate
description: A lyric editor that reads like the booklet inside an album.
colors:
  primary-300: "oklch(0.815 0.117 355)"
  primary-400: "oklch(0.725 0.158 355)"
  primary-500: "oklch(0.640 0.180 355)"
  secondary-300: "oklch(0.815 0.078 48)"
  neutral-100: "oklch(0.962 0.018 320)"
  neutral-200: "oklch(0.920 0.021 320)"
  neutral-300: "oklch(0.860 0.025 320)"
  neutral-400: "oklch(0.700 0.028 320)"
  neutral-600: "oklch(0.445 0.030 320)"
  neutral-700: "oklch(0.370 0.028 320)"
  neutral-800: "oklch(0.280 0.026 320)"
  neutral-900: "oklch(0.215 0.024 320)"
  neutral-950: "oklch(0.150 0.022 320)"
  success-300: "oklch(0.815 0.068 178)"
  warning-300: "oklch(0.815 0.085 80)"
  danger-300: "oklch(0.815 0.102 25)"
typography:
  display:
    fontFamily: "Inter, system-ui, Segoe UI, Roboto, Hiragino Sans, Noto Sans JP, Yu Gothic UI, sans-serif"
    fontSize: "2.125rem"
    fontWeight: 700
    lineHeight: 1.15
    letterSpacing: "-0.025em"
  display-wide:
    fontFamily: "Inter, system-ui, Segoe UI, Roboto, Hiragino Sans, Noto Sans JP, Yu Gothic UI, sans-serif"
    fontSize: "3rem"
    fontWeight: 700
    lineHeight: 1.15
    letterSpacing: "-0.025em"
  lyric:
    fontFamily: "Inter, system-ui, Segoe UI, Roboto, Hiragino Sans, Noto Sans JP, Yu Gothic UI, sans-serif"
    fontSize: "1.375rem"
    fontWeight: 500
    lineHeight: 1.45
  headline:
    fontFamily: "Inter, system-ui, Segoe UI, Roboto, Hiragino Sans, Noto Sans JP, Yu Gothic UI, sans-serif"
    fontSize: "1.125rem"
    fontWeight: 600
  title:
    fontFamily: "Inter, system-ui, Segoe UI, Roboto, Hiragino Sans, Noto Sans JP, Yu Gothic UI, sans-serif"
    fontSize: "1.125rem"
    fontWeight: 500
    lineHeight: 1.375
  body:
    fontFamily: "Inter, system-ui, Segoe UI, Roboto, Hiragino Sans, Noto Sans JP, Yu Gothic UI, sans-serif"
    fontSize: "1rem"
    fontWeight: 400
    lineHeight: 1.5
  body-small:
    fontFamily: "Inter, system-ui, Segoe UI, Roboto, Hiragino Sans, Noto Sans JP, Yu Gothic UI, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
  label:
    fontFamily: "Inter, system-ui, Segoe UI, Roboto, Hiragino Sans, Noto Sans JP, Yu Gothic UI, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 600
  mono:
    fontFamily: "JetBrains Mono, ui-monospace, Consolas, monospace"
    fontSize: "0.875rem"
    fontWeight: 400
rounded:
  md: "6px"
  xl: "12px"
  2xl: "16px"
spacing:
  line-gap: "4px"
  control-gap: "8px"
  form-gap: "16px"
  page-gutter: "24px"
  verse-gap: "32px"
  column-gap: "48px"
components:
  button-primary:
    backgroundColor: "{colors.primary-500}"
    textColor: "{colors.neutral-950}"
    typography: "{typography.label}"
    rounded: "{rounded.xl}"
    padding: "0 16px"
    height: "44px"
  button-primary-hover:
    backgroundColor: "{colors.primary-400}"
  button-quiet:
    backgroundColor: "{colors.neutral-800}"
    textColor: "{colors.neutral-100}"
    typography: "{typography.label}"
    rounded: "{rounded.xl}"
    padding: "0 16px"
    height: "44px"
  button-quiet-hover:
    backgroundColor: "{colors.neutral-700}"
  button-text:
    textColor: "{colors.neutral-300}"
    typography: "{typography.label}"
    rounded: "{rounded.xl}"
    padding: "0 16px"
    height: "44px"
  field:
    backgroundColor: "oklch(0.150 0.022 320 / 0.5)"
    textColor: "{colors.neutral-100}"
    typography: "{typography.body-small}"
    rounded: "{rounded.xl}"
    padding: "0 12px"
    height: "44px"
  field-search:
    backgroundColor: "oklch(0.150 0.022 320 / 0.5)"
    textColor: "{colors.neutral-100}"
    rounded: "{rounded.2xl}"
    padding: "0 48px"
    height: "56px"
  lyric-line:
    textColor: "{colors.neutral-100}"
    typography: "{typography.lyric}"
    rounded: "{rounded.2xl}"
    padding: "8px 14px"
  lyric-line-open:
    backgroundColor: "{colors.neutral-800}"
  lyric-translation:
    textColor: "{colors.secondary-300}"
    typography: "{typography.body}"
  top-bar:
    backgroundColor: "{colors.neutral-900}"
    padding: "12px 24px"
  bottom-bar:
    backgroundColor: "{colors.neutral-900}"
    padding: "8px 24px"
---

# Design System: LRC Translate

## Overview

**Creative North Star: "The Album Lyric Booklet"**

The editor reads like a lyric sheet, not a form. The song is plain text on a dark plum page, grouped into verses, with the translation in peach. Controls stay quiet until they are needed. Tapping a line makes that same text editable in place.

Design for a phone first. A wide screen adds room and puts original and translation side by side, like facing pages. All screens work in English and Indonesian.

The owner rejected boxed rows, many equally loud buttons, decorative gradients and glows, glass panels, and a generic AI-tool look.

**Key Characteristics:**
- Lyrics are the largest and brightest text after the title.
- Lists use space and thin dividers, not cards.
- A rose dotted underline means nobody has checked the translation.
- Rose fill marks the next step: Translate first, then Copy and Download.
- Exporting is always one tap away.
- Surfaces are flat, with no shadows.

## Colors

Dark plum neutrals carry the page, rose shows action and state, and peach is the voice of the translation. Tokens live in `frontend/src/index.css`, in OKLCH. That file also holds unused steps; the ones listed here are the system.

### Primary
- **Rose** (primary-500): fill of the button or approved pair for the next step, and of checkboxes. Its text is dark (neutral-950), not white.
- **Light Rose** (primary-400): main button hover, focus, the dotted underline, and the solid underline of the active switch option.
- **Pale Rose** (primary-300): loading spinners in search.

### Secondary
- **Peach** (secondary-300): translations only.

### Neutral
- **Plum Ground** (neutral-900): page and both pinned bars.
- **Raised Plum** (neutral-800): the open line, dialogs, quiet buttons, skeletons, and list dividers. At 50% it is the hover fill of a row.
- **Plum Line** (neutral-700): field borders and the edges of the bottom bar and tools section. Also the hover fill on Raised Plum.
- **Plum Line Hover** (neutral-600): field border on hover.
- **Deep Plum** (neutral-950): field fill at 50%, dialog backdrop at 70%, and text on rose.
- **Lyric White** (neutral-100): lyrics, titles, field text.
- **Soft White** (neutral-200): default body color and bottom bar text.
- **Supporting Text** (neutral-300): descriptions, labels, artist names, text buttons.
- **Muted Text** (neutral-400): placeholders, inactive options, missing translations. This is the dimmest text color; do not go darker.

### Status
- **Teal** (success-300), **Brass** (warning-300), and **Coral** (danger-300) color status text and icons. Always say the status in words too. Coral also marks destructive buttons.

### Named Rules
**The Never Color Alone Rule.** An unchecked translation has a rose dotted underline (2px, 6px below the text) and hidden text for screen readers. A checked translation is the same peach without the underline.

**The Role Name Rule.** Use the role tokens (primary, neutral, danger). Do not use Tailwind's default colors or raw values.

## Typography

**Display and Body Font:** Inter, with system and Japanese fallbacks
**Mono Font:** JetBrains Mono

**Character:** One family, with size and weight doing the work. Mono is only for data that lines up: timestamps, durations, and pasted LRC.

### Hierarchy
- **Display** (700, 2.125rem, 1.15): the page title, one per page. It becomes 3rem from 1024px.
- **Lyric** (500, 1.375rem, 1.45): the original or romaji line.
- **Headline** (600, 1.125rem): section headings such as Recent songs.
- **Title** (500, 1.125rem, 1.375): song names in lists.
- **Body** (400, 1rem, 1.5): translations and the tagline.
- **Small body** (400, 0.875rem): hints, field labels, status messages.
- **Label** (600, 0.875rem): buttons.
- **Mono** (400, 0.875rem): timestamps and durations.

### Named Rules
**The Same Type Rule.** The closed and open states of a line share the same type styles. Change them together.

**The 16px Field Rule.** On touch screens, inputs, textareas, and selects are at least 16px, so iOS does not zoom. The global stylesheet does this. Add `keep-size` only to a field that is already larger.

Set `lang` on lyrics and song titles so the browser picks the right font. Let titles and lyrics wrap instead of cutting them off.

## Layout

One centered column with 24px side gutters. It is 42rem wide at most. The editor widens to 64rem from 1024px, and each line becomes two equal columns with a 48px gap.

- **Verses:** 4px between lines, 32px between verses. Empty timed lines mark the breaks.
- **Row bleed:** clickable rows extend 14px past the text column, so the hover fill has padding while the text stays aligned with the page.
- **Editor order:** pinned top bar, title, artist and line count with Original/Romaji beside them, verses, less-used tools, pinned bottom bar. Put rare or destructive tools in the tools section, not in a bar.
- **Daily AI limit:** a closed row in the tools section, like the history. A used-up limit is told where the action was tried, with when to try again.
- **Forms:** one column on phones, two columns or a row from 640px.
- **Touch:** every control is at least 44px high. Icon buttons are 44px square, even with a 16px or 20px icon.
- **Between the bars:** wrap content in `.between-bars` (in `index.css`). Its scroll margins keep a focused control clear of both bars: 80px at the top, and the bottom bar's measured height plus 12px at the bottom. Do not use scroll padding on the page, because it also moves the page when a control inside a bar gets focus.

Indonesian labels can be longer than English ones. Let text wrap and do not fix button widths.

## Elevation & Depth

The system is flat and has no shadows. Depth comes from tone: the page is Plum Ground, whatever is open sits on Raised Plum, and fields sink into Deep Plum. The pinned bars are solid Plum Ground, and the bottom one has a line above it. The export options dialog darkens the page behind it, without blur.

## Shapes

Corners are soft and follow size: 16px for rows, dialogs, and large fields; 12px for buttons and fields; 6px for the focus ring around text edited in place. Borders belong to fields. Lists and sections use a single divider.

## Components

Shared styles are in `frontend/src/utils/ui.ts`. Use them before writing new ones. Icons are Lucide, 16px in buttons and 20px alone.

**Focus.** Every control shows keyboard focus: a 2px Light Rose outline with a 2px offset. Fields use a Light Rose border and a 2px ring at 40% instead. Text edited in place uses a solid 2px ring.

**Motion.** Motion is short and explains a change. Colors fade in 150ms, tool sections open in 200ms, and pages slide 16px and fade in 250ms. With reduced motion, sliding, height changes, smooth scrolling, and the skeleton pulse stop.

### Buttons
- **Shape:** 12px corners, 44px minimum height, 16px side padding.
- **Primary:** rose with dark text. The next step in the view.
- **Quiet:** Raised Plum with light text. A second choice.
- **Text:** no fill until hover. Navigation, cancel, and small actions.
- **Destructive:** a quiet button with Coral text. Ask first when it affects the whole song.
- **Disabled:** 50% opacity. While loading, a spinner replaces or joins the icon and the label stays, except during translation, where the elapsed time is shown.
- **Changing label:** reserve room for the longer label, so the button keeps its width when Copy becomes Copied.

**The One Primary Step Rule.** Each view has one primary step, and rose moves to it as the task moves. In the editor it is Translate while the song has no translation, then Copy and Download, and Translate becomes quiet. Copy and Download are the only approved pair of primary buttons.

### Text switch
Two or more plain text options for modes: Original/Romaji, Search/Paste, language. The active one is brighter, semibold, and has a solid rose underline. Solid means selected, dotted means unchecked. Set `aria-pressed`.

### Fields
A thin neutral-700 border over a Deep Plum fill. The border lightens on hover. Labels sit above in small Supporting Text. The search field is larger (56px high, 1.125rem text, 16px corners). Errors appear as Coral text near the field or action.

### Song lists
Used for search results and recent songs. The whole song area is the target, with the title above the artist. Rows are split by dividers and fill lightly on hover. A song that cannot be used stays visible, is muted, and says why.

### Lyric line (signature)
- **Timestamp:** above the lyric in both states, in small muted mono (0.875rem, Muted Text), so the lyric stays dominant. An empty line has it beside its music note.
- **Doubtful:** a line the AI reviewer doubts has a warning icon and the word "Doubtful" in Brass beside its timestamp. The reason appears only in the open line, under the text. The dotted underline stays, because the line is still unchecked.
- **Closed:** the whole line is one plain button. The translation sits below the lyric, or beside it from 1024px. An empty line shows a small music note.
- **Open:** the same text becomes editable on a Raised Plum surface. Font, size, line height, and padding stay the same, and the page scroll is corrected so the tapped line does not move. Fields grow with their text and have no border.
- **Actions:** the source of the translation, save status, timestamp field, and line actions appear only while open. One line is open at a time.
- **Saving:** edits save while typing or on leaving the field. Escape closes the line and saves.

### Top bar
Pinned on every screen size. Back is on the left, and shows only its icon below 640px. On the right are the export options icon, Copy, and Download. Copy and Download work in one tap, with no dialog in between, and always share the same style. They are quiet until the song has a translation, then rose.

After copying, the button shows a check and "Copied" for a moment. If copying fails, a short Coral message appears below it on Raised Plum.

### Bottom bar
Pinned, flat, and full width, with its content aligned to the page. Closed, it is one row: the unchecked count with previous and next, and Translate, which fills the row on phones when there is nothing to count. Once every line is checked, it says so. The count uses the same dotted underline as the lines. It names how many are doubtful, and the arrows visit those first.

Translation settings stay closed until Translate is tapped, for a new song too. On phones each label sits beside its field.

Progress and a successful result take the place of the count, so they need no row of their own; a result leaves after 8 seconds. After the check for doubtful lines, the result is what that check found, in one sentence, and the translation history keeps it. Only what needs attention gets an extra row above: a failure, an interruption, or why translating is blocked.

### Monitoring page
One column like the search page: the title, a text switch for the period, then each model as a heading over a two-column list of label and number, split by dividers. Days are closed sections underneath. No charts and no cards.

### Export options
A sheet from the bottom edge on phones, and a centered dialog up to 28rem wide from 640px. Changes apply at once and are remembered in the browser, so there is no save button. It closes with its button, Escape, or a tap outside.

## Do's and Don'ts

### Do:
- **Do** let lyrics and song names lead. Keep other controls quiet.
- **Do** keep Copy and Download one tap away while editing.
- **Do** use the dotted underline for unchecked translations, and only for that.
- **Do** keep text in place when it becomes editable.
- **Do** keep touch targets at 44px and touch fields at 16px or more.
- **Do** keep keyboard focus visible and respect reduced motion.
- **Do** check new screens on a phone and in both English and Indonesian.

### Don't:
- **Don't** put lyric lines or list items in bordered boxes.
- **Don't** show several equally loud buttons. Copy and Download are the only exception.
- **Don't** add decorative gradients, glows, shadows, or glass panels.
- **Don't** use color as the only sign of a state.
- **Don't** put white text on the rose button.

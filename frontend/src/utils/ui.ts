/** Shared control styles, see DESIGN.md. */
const BUTTON =
  "inline-flex min-h-11 items-center justify-center gap-2 rounded-xl px-4 text-sm font-semibold transition-colors disabled:cursor-not-allowed disabled:opacity-50";

/** The next step of a view: one button, or the editor's Copy and Download pair. */
export const BTN_PRIMARY = `${BUTTON} bg-primary-500 text-neutral-950 hover:bg-primary-400`;
export const BTN_QUIET = `${BUTTON} bg-neutral-800 text-neutral-100 hover:bg-neutral-700`;
/** Text only, for actions that should not compete. */
export const BTN_TEXT = `${BUTTON} text-neutral-300 hover:bg-neutral-700/60 hover:text-white`;

export const FIELD =
  "min-h-11 rounded-xl border border-neutral-700 bg-neutral-950/50 px-3 text-sm text-neutral-100 outline-none transition-colors placeholder:text-neutral-400 hover:border-neutral-600 focus:border-primary-400 focus:ring-2 focus:ring-primary-400/40";

/** One option of a small text switch; the active one is underlined. */
export const toggleOption = (active: boolean) =>
  `inline-flex min-h-11 items-center gap-1.5 rounded-xl px-2.5 text-sm transition-colors ${
    active
      ? "font-semibold text-neutral-100 underline decoration-primary-400 decoration-2 underline-offset-8"
      : "font-medium text-neutral-400 hover:text-neutral-100"
  }`;

/** Marks a translation nobody has checked. */
export const UNCHECKED =
  "underline decoration-primary-400 decoration-dotted decoration-2 underline-offset-[6px]";

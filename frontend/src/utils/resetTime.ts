import i18n from "../i18n";

/** When a daily limit resets, in the reader's language and time zone. */
export const formatResetTime = (iso: string) =>
  new Intl.DateTimeFormat(i18n.resolvedLanguage, { dateStyle: "medium", timeStyle: "short" }).format(new Date(iso));

/** Languages a track can be translated to, labelled in their own language. */
export const TARGET_LANGUAGES = [
  { code: "id", label: "Indonesia" },
  { code: "en", label: "English" },
  { code: "ja", label: "日本語" },
];

/** Same limit as maxInstructionRunes in backend/internal/httpapi/translate_handler.go. */
export const MAX_INSTRUCTIONS = 300;

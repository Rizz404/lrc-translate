/** The optional owner key, kept in this browser only (docs/decisions.md, ADR-028). */
const KEY = "lrc-translate:owner-key";

export function getOwnerKey(): string {
  try {
    return localStorage.getItem(KEY) ?? "";
  } catch {
    return ""; // storage blocked: the key only lifts a limit
  }
}

export function saveOwnerKey(value: string) {
  try {
    if (value) localStorage.setItem(KEY, value);
    else localStorage.removeItem(KEY);
  } catch {
    // see getOwnerKey
  }
}

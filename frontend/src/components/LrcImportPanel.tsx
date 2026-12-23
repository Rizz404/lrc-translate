import { useRef, useState } from "react";
import type { ChangeEvent, FormEvent } from "react";
import { useMutation } from "@tanstack/react-query";
import { useNavigate } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { FileUp, Loader2 } from "lucide-react";
import { api } from "../api/client";
import { useEditorStore } from "../store/editorStore";
import { errorMessage } from "../utils/errorMessage";
import { MAX_INSTRUCTIONS, TARGET_LANGUAGES } from "../utils/languages";
import { BTN_PRIMARY, BTN_QUIET, BTN_TEXT, FIELD } from "../utils/ui";

// maxLRCBytes and maxLRCLines in backend/internal/httpapi/tracks_handler.go.
// Checked here too so the message is in the user's language.
const MAX_BYTES = 200 * 1024;
const MAX_LINES = 500;
const TIMESTAMP_RE = /\[\d{1,3}:\d{2}(?:[.:]\d{1,3})?\]/g;

function readTag(lrc: string, tag: "ti" | "ar"): string {
  return lrc.match(new RegExp(`^\\s*\\[${tag}:([^\\]\\r\\n]*)\\]`, "im"))?.[1].trim() ?? "";
}

/** Turns LRC text the user already has into a track, optionally translating it right away. */
export function LrcImportPanel() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const requestTranslate = useEditorStore((s) => s.requestTranslate);
  const fileRef = useRef<HTMLInputElement>(null);

  const [lrc, setLrc] = useState("");
  const [title, setTitle] = useState("");
  const [artist, setArtist] = useState("");
  const [targetLang, setTargetLang] = useState("id");
  const [instructions, setInstructions] = useState("");
  const [inputError, setInputError] = useState<string | null>(null);

  const importMutation = useMutation({
    mutationFn: (_translate: boolean) => api.importLrc({ lrc, title, artist }),
    onSuccess: (track, translate) => {
      if (translate) requestTranslate({ trackId: track.id, targetLang, instructions });
      navigate(`/track/${track.id}`);
    },
  });

  async function handleFile(e: ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    e.target.value = ""; // so picking the same file again fires change
    if (!file) return;
    if (file.size > MAX_BYTES) {
      setInputError(t("lrcImport.tooLarge"));
      return;
    }
    try {
      setLrc(new TextDecoder("utf-8", { fatal: true }).decode(await file.arrayBuffer()));
      setInputError(null);
    } catch {
      setInputError(t("lrcImport.notUtf8"));
    }
  }

  function submit(translate: boolean) {
    // Each timestamp becomes one line.
    const lineCount = lrc.match(TIMESTAMP_RE)?.length ?? 0;
    const problem = !lineCount
      ? t("lrcImport.noTimestamps")
      : new Blob([lrc]).size > MAX_BYTES
        ? t("lrcImport.tooLarge")
        : lineCount > MAX_LINES
          ? t("lrcImport.tooManyLines")
          : null;
    setInputError(problem);
    if (!problem) importMutation.mutate(translate);
  }

  const error = inputError ?? (importMutation.isError ? errorMessage(importMutation.error, t) : null);

  return (
    <form
      onSubmit={(e: FormEvent) => {
        e.preventDefault();
        submit(true);
      }}
      className="flex w-full flex-col gap-4"
    >
      <div className="flex items-center justify-between gap-3">
        <label htmlFor="lrc-text" className="text-sm text-neutral-300">
          {t("lrcImport.textLabel")}
        </label>
        <button
          type="button"
          onClick={() => fileRef.current?.click()}
          className={`${BTN_TEXT} -mr-3 px-3!`}
        >
          <FileUp className="size-4" aria-hidden />
          {t("lrcImport.upload")}
        </button>
        <input ref={fileRef} type="file" accept=".lrc,.txt,text/plain" onChange={handleFile} hidden />
      </div>
      <textarea
        id="lrc-text"
        value={lrc}
        onChange={(e) => {
          setLrc(e.target.value);
          setInputError(null);
        }}
        rows={10}
        spellCheck={false}
        placeholder={"[00:12.34]…\n[00:15.80]…"}
        aria-describedby={error ? "lrc-error" : undefined}
        aria-invalid={!!inputError}
        className={`${FIELD} -mt-2 w-full resize-y rounded-2xl! p-4! font-mono leading-relaxed`}
      />

      <div className="grid gap-4 sm:grid-cols-2">
        <label className="flex min-w-0 flex-col gap-1.5 text-sm text-neutral-300">
          {t("lrcImport.title")}
          <input
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            placeholder={readTag(lrc, "ti") || t("lrcImport.optional")}
            className={`${FIELD} w-full`}
          />
        </label>
        <label className="flex min-w-0 flex-col gap-1.5 text-sm text-neutral-300">
          {t("lrcImport.artist")}
          <input
            value={artist}
            onChange={(e) => setArtist(e.target.value)}
            placeholder={readTag(lrc, "ar") || t("lrcImport.optional")}
            className={`${FIELD} w-full`}
          />
        </label>
        <label className="flex min-w-0 flex-col gap-1.5 text-sm text-neutral-300">
          {t("translate.targetLabel")}
          <select value={targetLang} onChange={(e) => setTargetLang(e.target.value)} className={`${FIELD} w-full`}>
            {TARGET_LANGUAGES.map((l) => (
              <option key={l.code} value={l.code}>
                {l.label}
              </option>
            ))}
          </select>
        </label>
        <label className="flex min-w-0 flex-col gap-1.5 text-sm text-neutral-300">
          {t("translate.instructionsLabel")}
          <input
            value={instructions}
            onChange={(e) => setInstructions(e.target.value)}
            maxLength={MAX_INSTRUCTIONS}
            placeholder={t("translate.instructionsPlaceholder")}
            className={`${FIELD} w-full`}
          />
        </label>
      </div>

      {error && (
        <p id="lrc-error" role="alert" className="text-sm text-danger-300">
          {error}
        </p>
      )}

      <div className="flex flex-col gap-2 sm:flex-row">
        <button
          type="submit"
          disabled={importMutation.isPending || !lrc.trim()}
          className={BTN_PRIMARY}
        >
          {importMutation.isPending && <Loader2 className="size-4 animate-spin" aria-hidden />}
          {t("lrcImport.createAndTranslate")}
        </button>
        <button
          type="button"
          onClick={() => submit(false)}
          disabled={importMutation.isPending || !lrc.trim()}
          className={BTN_QUIET}
        >
          {t("lrcImport.createOnly")}
        </button>
      </div>
    </form>
  );
}

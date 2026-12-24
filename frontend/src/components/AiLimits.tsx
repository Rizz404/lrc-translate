import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { ChevronDown, Loader2 } from "lucide-react";
import { api } from "../api/client";
import { errorMessage } from "../utils/errorMessage";
import { getOwnerKey, saveOwnerKey } from "../utils/ownerKey";
import { formatResetTime } from "../utils/resetTime";
import { BTN_QUIET, FIELD } from "../utils/ui";

/** What is left of today's AI limits, and where the owner enters their key. */
export function AiLimits() {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const [open, setOpen] = useState(false);
  const [typed, setTyped] = useState("");
  const [stored, setStored] = useState(getOwnerKey);
  const [rejected, setRejected] = useState(false);

  // Asked only once opened, so the figures are those of that moment.
  const query = useQuery({ queryKey: ["limits"], queryFn: () => api.limits(), enabled: open, staleTime: 0 });
  const limits = query.data;

  const save = useMutation({
    // A key is kept only after the server accepted it. Keys are plain ASCII,
    // and a request header cannot carry much else.
    mutationFn: async (key: string) => (/^[\x21-\x7e]+$/.test(key) ? api.limits(key) : null),
    onSuccess: (checked, key) => {
      setRejected(!checked?.owner);
      if (checked) queryClient.setQueryData(["limits"], checked);
      if (!checked?.owner) return;
      saveOwnerKey(key);
      setStored(key);
      setTyped("");
    },
  });

  function submit(event: FormEvent) {
    event.preventDefault();
    if (typed.trim()) save.mutate(typed.trim());
  }

  function remove() {
    saveOwnerKey("");
    setStored("");
    setRejected(false);
    queryClient.invalidateQueries({ queryKey: ["limits"] });
  }

  return (
    <details className="group text-sm" onToggle={(e) => setOpen(e.currentTarget.open)}>
      <summary className="flex min-h-11 cursor-pointer list-none items-center gap-x-3 py-4 [&::-webkit-details-marker]:hidden">
        <span className="font-semibold text-neutral-100">{t("limits.title")}</span>
        <ChevronDown className="ml-auto size-4 text-neutral-400 transition-transform group-open:rotate-180" />
      </summary>

      <div className="flex flex-col gap-3 pb-4 text-neutral-300">
        {query.isError && <p className="text-danger-300">{errorMessage(query.error, t)}</p>}
        {query.isLoading && <Loader2 className="size-4 animate-spin" aria-hidden />}
        {limits && (
          <>
            <div className="flex flex-col gap-1 tabular-nums">
              <p>
                {limits.owner
                  ? t("limits.owner")
                  : t("limits.visitor", { used: limits.visitor.used, limit: limits.visitor.limit })}
              </p>
              <p>{t("limits.server", { used: limits.server.used, limit: limits.server.limit })}</p>
              <p>{t("limits.reset", { time: formatResetTime(limits.reset_at) })}</p>
            </div>
            <p className="max-w-prose">{t("limits.explain")}</p>

            {limits.owner_access && !limits.owner && (
              <form onSubmit={submit} className="flex flex-col gap-2 sm:flex-row sm:items-end">
                <label className="flex flex-col gap-1.5 sm:flex-1">
                  {t("limits.keyLabel")}
                  <input
                    type="password"
                    autoComplete="off"
                    value={typed}
                    onChange={(e) => setTyped(e.target.value)}
                    className={FIELD}
                  />
                </label>
                <button type="submit" disabled={save.isPending || !typed.trim()} className={BTN_QUIET}>
                  {save.isPending && <Loader2 className="size-4 animate-spin" aria-hidden />}
                  {t("limits.save")}
                </button>
              </form>
            )}
            <p role="status" className="text-warning-300 empty:hidden">
              {limits.key_locked ? t("limits.locked") : rejected ? t("limits.rejected") : ""}
            </p>
            {save.isError && <p className="text-danger-300">{errorMessage(save.error, t)}</p>}

            {limits.owner && limits.client.address && (
              <p className="break-words">
                {t("limits.address", { address: limits.client.address, source: limits.client.source })}
              </p>
            )}
          </>
        )}
        {stored && (
          <button type="button" onClick={remove} className={`${BTN_QUIET} self-start`}>
            {t("limits.remove")}
          </button>
        )}
      </div>
    </details>
  );
}

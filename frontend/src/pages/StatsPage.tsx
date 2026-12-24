import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { Link } from "react-router-dom";
import { ArrowLeft, ChevronDown } from "lucide-react";
import { api } from "../api/client";
import type { StatsPeriod, Usage } from "../api/types";
import { LanguageSwitcher } from "../components/LanguageSwitcher";
import { errorMessage } from "../utils/errorMessage";
import { BTN_TEXT, toggleOption } from "../utils/ui";

const PERIODS = ["7", "30", "all"] as const;

/** Numbers of one model, over the chosen period or on one day. */
function Figures({ usage }: { usage: Usage }) {
  const { t, i18n } = useTranslation();
  const number = new Intl.NumberFormat(i18n.resolvedLanguage);
  const money = new Intl.NumberFormat(i18n.resolvedLanguage, {
    style: "currency",
    currency: "USD",
    maximumFractionDigits: 4,
  });
  const seconds = new Intl.NumberFormat(i18n.resolvedLanguage, { maximumFractionDigits: 1 });

  /** A total that only some requests reported says so; none at all is unknown. */
  const reported = (known: number, value: string) => {
    if (known === 0) return t("stats.unknown");
    if (known >= usage.requests) return value;
    return t("stats.partial", { value, known: number.format(known), total: number.format(usage.requests) });
  };

  const rows = [
    ["requests", number.format(usage.requests)],
    ["failures", number.format(usage.failures)],
    ["fallbacks", number.format(usage.fallbacks)],
    ["duration", t("stats.seconds", { value: seconds.format(usage.duration_ms / 1000 / usage.requests) })],
    ["input", reported(usage.token_requests, number.format(usage.input_tokens))],
    ["output", reported(usage.token_requests, number.format(usage.output_tokens))],
    ["cost", reported(usage.cost_requests, money.format(usage.cost))],
  ] as const;

  return (
    <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm">
      {rows.map(([key, value]) => (
        <div key={key} className="contents">
          <dt className="text-neutral-300">{t(`stats.${key}`)}</dt>
          <dd className="text-right break-words text-neutral-100 tabular-nums">{value}</dd>
        </div>
      ))}
    </dl>
  );
}

/** The public AI monitoring page: totals only, see docs/decisions.md (ADR-024). */
export function StatsPage() {
  const { t, i18n } = useTranslation();
  const [period, setPeriod] = useState<StatsPeriod>("30");
  const { data, error, isLoading } = useQuery({ queryKey: ["ai-stats", period], queryFn: () => api.aiStats(period) });
  const date = new Intl.DateTimeFormat(i18n.resolvedLanguage, { dateStyle: "medium", timeZone: "UTC" });
  const days = [...new Set(data?.days.map((d) => d.day!))];

  return (
    <div className="mx-auto flex min-h-svh max-w-2xl flex-col px-6 pt-3">
      <div>
        <Link to="/" className={`${BTN_TEXT} -ml-3 px-3!`}>
          <ArrowLeft className="size-5" aria-hidden />
          {t("editor.back")}
        </Link>
      </div>
      <header className="pt-4">
        <h1 className="text-[2.125rem] leading-[1.15] font-bold tracking-tight text-neutral-100 lg:text-5xl">
          {t("stats.title")}
        </h1>
        <p className="mt-3 max-w-prose text-pretty text-neutral-300">{t("stats.intro")}</p>
      </header>

      <main className="mt-6">
        <div role="group" aria-label={t("stats.periodLabel")} className="-mx-2.5 flex flex-wrap">
          {PERIODS.map((p) => (
            <button key={p} onClick={() => setPeriod(p)} aria-pressed={period === p} className={toggleOption(period === p)}>
              {t(`stats.period_${p}`)}
            </button>
          ))}
        </div>

        {isLoading && <p className="py-6 text-neutral-300">{t("stats.loading")}</p>}
        {error && (
          <p role="alert" className="py-6 text-danger-300">
            {errorMessage(error, t)}
          </p>
        )}
        {data && data.models.length === 0 && <p className="py-6 text-neutral-300">{t("stats.empty")}</p>}

        {data && data.models.length > 0 && (
          <>
            <ul className="mt-2 divide-y divide-neutral-800">
              {data.models.map((usage) => (
                <li key={usage.model} className="py-4">
                  <h2 className="mb-2 text-lg font-semibold break-words text-neutral-100">{usage.model}</h2>
                  <Figures usage={usage} />
                </li>
              ))}
            </ul>

            <h2 className="mt-10 text-lg font-semibold text-neutral-100">{t("stats.byDay")}</h2>
            <p className="mt-1 text-sm text-neutral-300">{t("stats.utc")}</p>
            <ul className="mt-2 divide-y divide-neutral-800">
              {days.map((day) => (
                <li key={day}>
                  <details className="group">
                    <summary className="flex min-h-11 cursor-pointer list-none items-center justify-between gap-2 text-sm font-semibold text-neutral-100 [&::-webkit-details-marker]:hidden">
                      {date.format(new Date(day))}
                      <ChevronDown className="size-4 text-neutral-400 transition-transform group-open:rotate-180" aria-hidden />
                    </summary>
                    {data.days
                      .filter((d) => d.day === day)
                      .map((usage) => (
                        <div key={usage.model} className="pb-4">
                          <h3 className="mb-1 text-sm break-words text-neutral-100">{usage.model}</h3>
                          <Figures usage={usage} />
                        </div>
                      ))}
                  </details>
                </li>
              ))}
            </ul>
          </>
        )}
      </main>

      <footer className="mt-auto pt-16 pb-6">
        <LanguageSwitcher />
      </footer>
    </div>
  );
}

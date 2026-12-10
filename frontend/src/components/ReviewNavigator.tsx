import { useTranslation } from "react-i18next";
import { AlertTriangle, ChevronDown, ChevronUp } from "lucide-react";

interface Props {
  total: number;
  /** Index into the needs-review lines, or -1 before the first jump. */
  position: number;
  onStep: (step: 1 | -1) => void;
  className?: string;
}

/** "5 lines need a check · 2 of 5 [up] [down]" - jumps between flagged lines. */
export function ReviewNavigator({ total, position, onStep, className = "" }: Props) {
  const { t } = useTranslation();
  if (total === 0) return null;

  const btn =
    "tap inline-flex items-center justify-center rounded-md p-1.5 text-warning-300 transition-colors hover:bg-warning-500/15 hover:text-warning-200";

  return (
    <div className={`items-center gap-1 text-xs text-warning-300 ${className}`}>
      <AlertTriangle className="size-3.5 shrink-0" />
      <span className="ml-1 font-medium">{t("editor.reviewSummary", { count: total })}</span>
      {position >= 0 && (
        <span className="ml-1 text-warning-300/80 tabular-nums">
          · {t("editor.reviewPosition", { current: Math.min(position, total - 1) + 1, total })}
        </span>
      )}
      <button onClick={() => onStep(-1)} aria-label={t("editor.reviewPrev")} title={t("editor.reviewPrev")} className={`ml-1 ${btn}`}>
        <ChevronUp className="size-4" />
      </button>
      <button onClick={() => onStep(1)} aria-label={t("editor.reviewNext")} title={t("editor.reviewNext")} className={btn}>
        <ChevronDown className="size-4" />
      </button>
    </div>
  );
}

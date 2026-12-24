import { useTranslation } from "react-i18next";
import { ChevronDown, ChevronUp } from "lucide-react";
import { UNCHECKED } from "../utils/ui";

export interface Review {
  total: number;
  /** 1-based place of the open line among the unchecked ones, 0 when it is not one. */
  position: number;
  /** How many of them the AI reviewer doubts; those are stepped through first. */
  doubtful: number;
  onStep: (step: 1 | -1) => void;
}

interface Props extends Review {
  /** Shown instead of the count, for news about the translation. */
  note?: string;
}

/** Count of unchecked lines, underlined the way they are, and buttons to jump between them. */
export function ReviewNavigator({ total, position, doubtful, onStep, note }: Props) {
  const { t } = useTranslation();
  const btn =
    "inline-flex size-11 items-center justify-center rounded-xl text-neutral-200 transition-colors hover:bg-neutral-800 hover:text-white";

  return (
    <div className="flex min-w-0 flex-1 items-center gap-1">
      <p aria-hidden={!!note} className="min-w-0 flex-1 text-sm leading-snug break-words text-neutral-200 tabular-nums">
        {note ?? (
          <span className={UNCHECKED}>
            {position > 0
              ? t("editor.reviewPosition", { current: position, total })
              : doubtful > 0
                ? t("editor.reviewSummaryDoubtful", { count: total, doubtful })
                : t("editor.reviewSummary", { count: total })}
          </span>
        )}
      </p>
      <button onClick={() => onStep(-1)} aria-label={t("editor.reviewPrev")} className={btn}>
        <ChevronUp className="size-5" />
      </button>
      <button onClick={() => onStep(1)} aria-label={t("editor.reviewNext")} className={btn}>
        <ChevronDown className="size-5" />
      </button>
    </div>
  );
}

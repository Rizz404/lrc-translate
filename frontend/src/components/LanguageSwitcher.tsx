import { useTranslation } from "react-i18next";
import { SUPPORTED_LANGUAGES } from "../i18n";
import { toggleOption } from "../utils/ui";

export function LanguageSwitcher() {
  const { t, i18n } = useTranslation();
  const current = i18n.resolvedLanguage;

  return (
    <div role="group" aria-label={t("common.language")} className="-mx-2.5 flex">
      {SUPPORTED_LANGUAGES.map((l) => (
        <button
          key={l.code}
          lang={l.code}
          onClick={() => i18n.changeLanguage(l.code)}
          aria-pressed={current === l.code}
          className={toggleOption(current === l.code)}
        >
          {l.label}
        </button>
      ))}
    </div>
  );
}

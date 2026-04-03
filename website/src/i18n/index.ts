import en from "./en";
import vi from "./vi";
import zh from "./zh";
import ja from "./ja";
import ko from "./ko";

export const locales = ["en", "vi", "zh", "ja", "ko"] as const;
export type Locale = (typeof locales)[number];

export const localeNames: Record<Locale, string> = {
	en: "English",
	vi: "Tiếng Việt",
	zh: "中文",
	ja: "日本語",
	ko: "한국어",
};

export const localeFlags: Record<Locale, string> = {
	en: "🇬🇧",
	vi: "🇻🇳",
	zh: "🇨🇳",
	ja: "🇯🇵",
	ko: "🇰🇷",
};

const translations: Record<Locale, typeof en> = { en, vi, zh, ja, ko };

export function getLocale(lang?: string): Locale {
	if (lang && locales.includes(lang as Locale)) return lang as Locale;
	return "en";
}

export function t(locale: Locale) {
	return translations[locale] || translations.en;
}

export function localePath(locale: Locale, path: string): string {
	if (locale === "en") return path;
	return `/${locale}${path}`;
}

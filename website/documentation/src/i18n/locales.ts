export const locales = {
  en: { name: 'English' },
  es: { name: 'Español' },
} as const;

export type Locale = keyof typeof locales;
export const defaultLocale: Locale = 'en';

export function isLocale(lang: string): lang is Locale {
  return Object.hasOwn(locales, lang);
}

export function getLocale(lang: string): Locale {
  if (isLocale(lang)) return lang;
  throw new Error(`Unsupported documentation language: ${lang}`);
}

export function documentationPath(locale: Locale, path: string): string {
  return `${locale === defaultLocale ? '/' : `/${locale}/`}${path}`;
}

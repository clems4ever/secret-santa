import { createContext, useContext } from 'react'
import type { Language, Messages } from './messages'

export interface I18n {
  language: Language
  t: Messages
  setLanguage: (l: Language) => void
  formatDate: (iso: string) => string
  /** Event day (YYYY-MM-DD) as a full date. */
  formatDay: (day: string) => string
  /** Event day (YYYY-MM-DD) in a compact form. */
  formatDayShort: (day: string) => string
  /** "Tomorrow", "In 19 days"… */
  formatRelativeDay: (day: string) => string
  /** Translates an API error by its code, falling back to its message. */
  errorMessage: (e: unknown) => string
}

export const I18nContext = createContext<I18n | null>(null)

export function useI18n(): I18n {
  const ctx = useContext(I18nContext)
  if (!ctx) throw new Error('I18nProvider missing')
  return ctx
}

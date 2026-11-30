import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import { ApiError } from '../api/client'
import { languages, messages, type Language, type Messages } from './messages'

const STORAGE_KEY = 'santa.language'

export function isLanguage(value: unknown): value is Language {
  return typeof value === 'string' && (languages as string[]).includes(value)
}

/** The user's own choice wins over the server's default language. */
export function initialLanguage(serverDefault: string | undefined, storage: Pick<Storage, 'getItem'> = localStorage): Language {
  const saved = storage.getItem(STORAGE_KEY)
  if (isLanguage(saved)) return saved
  return isLanguage(serverDefault) ? serverDefault : 'en'
}

export interface I18n {
  language: Language
  t: Messages
  setLanguage: (l: Language) => void
  formatDate: (iso: string) => string
  /** Translates an API error by its code, falling back to its message. */
  errorMessage: (e: unknown) => string
}

const I18nContext = createContext<I18n | null>(null)

export function I18nProvider({ initial, children }: { initial: Language; children: ReactNode }) {
  const [language, setLang] = useState<Language>(initial)

  useEffect(() => {
    document.documentElement.lang = language
  }, [language])

  const setLanguage = useCallback((l: Language) => {
    localStorage.setItem(STORAGE_KEY, l)
    setLang(l)
  }, [])

  const value = useMemo<I18n>(() => {
    const t = messages[language]
    const dates = new Intl.DateTimeFormat(language, { month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit' })
    return {
      language,
      t,
      setLanguage,
      formatDate: (iso) => dates.format(new Date(iso)),
      errorMessage: (e) => {
        if (e instanceof ApiError && e.code && t.errors[e.code]) return t.errors[e.code]
        return e instanceof Error ? e.message : t.common.somethingWrong
      },
    }
  }, [language, setLanguage])

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>
}

export function useI18n(): I18n {
  const ctx = useContext(I18nContext)
  if (!ctx) throw new Error('I18nProvider missing')
  return ctx
}

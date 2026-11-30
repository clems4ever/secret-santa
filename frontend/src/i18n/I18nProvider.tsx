import { DatesProvider } from '@mantine/dates'
import 'dayjs/locale/fr'
import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react'
import { ApiError } from '../api/client'
import { formatDayLong, formatDayShort, formatRelativeDay } from './dates'
import { STORAGE_KEY } from './language'
import { messages, type Language } from './messages'
import { I18nContext, type I18n } from './useI18n'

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
      formatDay: (day) => formatDayLong(day, language),
      formatDayShort: (day) => formatDayShort(day, language),
      formatRelativeDay: (day) => formatRelativeDay(day, language),
      errorMessage: (e) => {
        const translated = e instanceof ApiError && e.code ? t.errors[e.code] : undefined
        if (translated) return translated
        return e instanceof Error ? e.message : t.common.somethingWrong
      },
    }
  }, [language, setLanguage])

  return (
    <I18nContext.Provider value={value}>
      <DatesProvider settings={{ locale: language, firstDayOfWeek: language === 'fr' ? 1 : 0 }}>{children}</DatesProvider>
    </I18nContext.Provider>
  )
}

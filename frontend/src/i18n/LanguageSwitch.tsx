import { SegmentedControl } from '@mantine/core'
import { useI18n } from './I18nProvider'
import { languageNames, languages, type Language } from './messages'
import classes from './LanguageSwitch.module.css'

export function LanguageSwitch({ variant = 'light' }: { variant?: 'light' | 'dark' }) {
  const { language, setLanguage, t } = useI18n()
  return (
    <SegmentedControl
      size="xs"
      radius="xl"
      value={language}
      onChange={(v) => setLanguage(v as Language)}
      aria-label={t.common.language}
      className={variant === 'dark' ? classes.dark : undefined}
      data={languages.map((l) => ({
        value: l,
        label: <span title={languageNames[l]} aria-label={languageNames[l]}>{l.toUpperCase()}</span>,
      }))}
    />
  )
}

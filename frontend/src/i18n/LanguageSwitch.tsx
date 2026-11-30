import { Anchor, Group, Menu } from '@mantine/core'
import { IconCheck, IconLanguage } from '@tabler/icons-react'
import { useI18n } from './I18nProvider'
import { languageNames, languages } from './messages'

/** Language choices for a dropdown menu, e.g. the account menu. */
export function LanguageMenuItems() {
  const { language, setLanguage, t } = useI18n()
  return (
    <>
      <Menu.Label>{t.common.language}</Menu.Label>
      {languages.map((l) => (
        <Menu.Item
          key={l}
          lang={l}
          onClick={() => setLanguage(l)}
          rightSection={l === language ? <IconCheck size={14} aria-hidden /> : null}
          aria-current={l === language ? 'true' : undefined}
        >
          {languageNames[l]}
        </Menu.Item>
      ))}
    </>
  )
}

/** A discreet link offering the other language(s), for pages without a menu. */
export function LanguageLinks({ color }: { color?: string }) {
  const { language, setLanguage } = useI18n()
  return (
    <Group gap="sm" justify="center">
      {languages
        .filter((l) => l !== language)
        .map((l) => (
          <Anchor
            key={l}
            component="button"
            type="button"
            lang={l}
            size="xs"
            c={color}
            onClick={() => setLanguage(l)}
          >
            <Group gap={4} wrap="nowrap">
              <IconLanguage size={13} aria-hidden />
              {languageNames[l]}
            </Group>
          </Anchor>
        ))}
    </Group>
  )
}

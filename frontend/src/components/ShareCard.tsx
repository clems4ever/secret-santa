import { ActionIcon, Button, Card, CopyButton, Group, Text, TextInput, Tooltip } from '@mantine/core'
import { IconCheck, IconCopy, IconShare3 } from '@tabler/icons-react'
import { useI18n } from '../i18n/I18nProvider'

export function ShareCard({ url, title }: { url: string; title: string }) {
  const { t } = useI18n()
  const canShare = typeof navigator !== 'undefined' && typeof navigator.share === 'function'
  return (
    <Card padding="lg">
      <Text fw={600}>{t.share.title}</Text>
      <Text size="sm" c="dimmed" mb="sm">
        {t.share.text}
      </Text>
      <TextInput
        value={url}
        readOnly
        aria-label={t.share.link}
        onFocus={(e) => e.currentTarget.select()}
        radius="xl"
        rightSectionWidth={44}
        rightSection={
          <CopyButton value={url} timeout={2000}>
            {({ copied, copy }) => (
              <Tooltip label={copied ? t.share.copied : t.share.copy} withArrow>
                <ActionIcon
                  color={copied ? 'pine' : 'berry'}
                  variant={copied ? 'light' : 'filled'}
                  radius="xl"
                  onClick={copy}
                  aria-label={copied ? t.share.copied : t.share.copy}
                >
                  {copied ? <IconCheck size={16} /> : <IconCopy size={16} />}
                </ActionIcon>
              </Tooltip>
            )}
          </CopyButton>
        }
      />
      {canShare && (
        <Group mt="sm">
          <Button
            variant="light"
            fullWidth
            leftSection={<IconShare3 size={18} />}
            onClick={() => navigator.share({ title: t.share.shareTitle(title), url }).catch(() => {})}
          >
            {t.share.share}
          </Button>
        </Group>
      )}
    </Card>
  )
}

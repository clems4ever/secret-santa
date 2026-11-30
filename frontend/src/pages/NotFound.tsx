import { Button, Stack, Text, Title } from '@mantine/core'
import { Link } from 'react-router-dom'
import { useI18n } from '../i18n/I18nProvider'

export function NotFound({ message }: { message?: string }) {
  const { t } = useI18n()
  return (
    <Stack align="center" py={80} gap="sm" ta="center">
      <Title order={2}>{t.notFound.title}</Title>
      <Text c="dimmed">{message ?? t.notFound.text}</Text>
      <Button component={Link} to="/" variant="light" mt="sm">
        {t.notFound.back}
      </Button>
    </Stack>
  )
}

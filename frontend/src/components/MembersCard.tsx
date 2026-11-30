import { Badge, Button, Card, Group, Stack, Text } from '@mantine/core'
import { IconUserMinus } from '@tabler/icons-react'
import type { Person, Project } from '../api/types'
import { useI18n } from '../i18n/I18nProvider'
import { PersonAvatar } from './PersonAvatar'

interface Props {
  project: Project
  currentUserId: string
  onRemove: (member: Person) => void
}

export function MembersCard({ project, currentUserId, onRemove }: Props) {
  const { t } = useI18n()
  const canRemove = project.isOwner && !project.drawnAt
  return (
    <Card padding="lg">
      <Group justify="space-between" mb="md">
        <Text fw={600}>{t.members.title}</Text>
        <Badge variant="default" radius="sm">
          {project.members.length}
        </Badge>
      </Group>
      <Stack gap="sm">
        {project.members.map((m) => (
          <Group key={m.id} justify="space-between" wrap="nowrap">
            <Group gap="sm" wrap="nowrap" miw={0}>
              <PersonAvatar person={m} size={36} />
              <Text size="sm" fw={500} truncate>
                {m.name}
                {m.id === currentUserId && (
                  <Text span c="dimmed" fw={400}>
                    {' '}
                    {t.members.you}
                  </Text>
                )}
              </Text>
            </Group>
            {m.id === project.owner.id ? (
              <Badge size="sm" variant="light" color="berry">
                {t.members.organizer}
              </Badge>
            ) : (
              canRemove && (
                <Button
                  variant="subtle"
                  color="red"
                  size="compact-sm"
                  leftSection={<IconUserMinus size={15} />}
                  onClick={() => onRemove(m)}
                  aria-label={t.members.removeMember(m.name)}
                >
                  {t.members.remove}
                </Button>
              )
            )}
          </Group>
        ))}
      </Stack>
    </Card>
  )
}

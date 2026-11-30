import { ActionIcon, Badge, Card, Group, Stack, Text, Tooltip } from '@mantine/core'
import { IconX } from '@tabler/icons-react'
import type { Project } from '../api/types'
import { useI18n } from '../i18n/I18nProvider'
import { PersonAvatar } from './PersonAvatar'

interface Props {
  project: Project
  currentUserId: string
  onRemove: (memberId: string) => void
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
                <Tooltip label={t.members.remove}>
                  <ActionIcon variant="subtle" color="gray" onClick={() => onRemove(m.id)} aria-label={t.members.removeMember(m.name)}>
                    <IconX size={16} />
                  </ActionIcon>
                </Tooltip>
              )
            )}
          </Group>
        ))}
      </Stack>
    </Card>
  )
}

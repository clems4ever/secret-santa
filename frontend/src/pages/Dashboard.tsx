import { Alert, AvatarGroup, Box, Button, Card, Group, SimpleGrid, Skeleton, Stack, Text, ThemeIcon, Title } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconCalendarEvent, IconGift, IconPlus } from '@tabler/icons-react'
import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useApi, useSession } from '../api/context'
import type { Project } from '../api/types'
import { firstName } from '../i18n/names'
import { useI18n } from '../i18n/useI18n'
import { ProjectFormModal } from '../components/ProjectFormModal'
import { OrnamentGarland } from '../components/festive/Ornament'
import { Snowfall } from '../components/festive/Snowfall'
import { PersonAvatar } from '../components/PersonAvatar'
import { StatusBadge } from '../components/StatusBadge'
import classes from './Dashboard.module.css'

function ProjectCard({ project }: { project: Project }) {
  const { t, formatDayShort, formatRelativeDay } = useI18n()
  const shown = project.members.slice(0, 5)
  return (
    <Card component={Link} to={`/p/${project.id}`} className={classes.card} padding="lg">
      <Group justify="space-between" align="flex-start" wrap="nowrap" mb={6}>
        <Text fw={600} fz="lg" lineClamp={1}>
          {project.title}
        </Text>
        <StatusBadge project={project} />
      </Group>
      {project.eventDate && (
        <Group gap={6} mb={6} c="berry.7" wrap="nowrap" data-testid="card-date">
          <IconCalendarEvent size={15} stroke={1.8} aria-hidden />
          <Text size="sm" fw={600} c="inherit">
            {formatDayShort(project.eventDate)}
          </Text>
          <Text size="sm" c="dimmed">
            · {formatRelativeDay(project.eventDate)}
          </Text>
        </Group>
      )}
      <Text c="dimmed" size="sm" lineClamp={2} mih={40}>
        {project.description || t.dashboard.noDescription}
      </Text>
      <Group justify="space-between" mt="md">
        <AvatarGroup spacing={6}>
          {shown.map((m) => (
            <PersonAvatar key={m.id} person={m} size={30} />
          ))}
        </AvatarGroup>
        <Text size="xs" c="dimmed">
          {t.dashboard.members(project.members.length)}
        </Text>
      </Group>
    </Card>
  )
}

function EmptyState({ onCreate }: { onCreate: () => void }) {
  const { t } = useI18n()
  return (
    <Card padding="xl" className={classes.empty}>
      <Stack align="center" ta="center" gap="sm" py="xl">
        <ThemeIcon variant="gradient" size={64} radius="xl">
          <IconGift size={34} stroke={1.6} />
        </ThemeIcon>
        <Title order={3} mt="sm">
          {t.dashboard.emptyTitle}
        </Title>
        <Text c="dimmed" maw={340}>
          {t.dashboard.emptyText}
        </Text>
        <Button leftSection={<IconPlus size={18} />} onClick={onCreate} mt="sm" size="md">
          {t.dashboard.newGroup}
        </Button>
      </Stack>
    </Card>
  )
}

export function Dashboard() {
  const api = useApi()
  const { user } = useSession()
  const { t, errorMessage } = useI18n()
  const navigate = useNavigate()
  const [projects, setProjects] = useState<Project[] | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [opened, { open, close }] = useDisclosure(false)

  useEffect(() => {
    api.listProjects().then(setProjects, (e: unknown) => setError(errorMessage(e)))
  }, [api, errorMessage])

  const first = firstName(user.name)

  return (
    <Stack gap="xl">
      <Box className={classes.hero} p={{ base: 'lg', sm: 32 }}>
        <Snowfall count={30} />
        <OrnamentGarland compact />
        <Stack gap={6} pos="relative" maw={{ base: '62%', sm: '70%' }}>
          <Text size="sm" fw={600} c="gold.3" tt="uppercase" lts={1.2}>
            {t.dashboard.hi(first)}
          </Text>
          <Title order={1} c="white" fz={{ base: 28, sm: 36 }} lh={1.1}>
            {t.dashboard.title}
          </Title>
          <Text c="rgba(255,255,255,0.75)" size="sm">
            {t.dashboard.subtitle}
          </Text>
          {projects && projects.length > 0 && (
            <Button
              leftSection={<IconPlus size={18} />}
              onClick={open}
              variant="white"
              color="berry"
              mt="sm"
              w="fit-content"
            >
              {t.dashboard.newGroup}
            </Button>
          )}
        </Stack>
      </Box>

      {error && (
        <Alert color="red" title={t.dashboard.loadError}>
          {error}
        </Alert>
      )}

      {!projects && !error && (
        <SimpleGrid cols={{ base: 1, sm: 2 }} data-testid="loading">
          <Skeleton h={150} radius="lg" />
          <Skeleton h={150} radius="lg" />
        </SimpleGrid>
      )}

      {projects?.length === 0 && <EmptyState onCreate={open} />}

      {projects && projects.length > 0 && (
        <SimpleGrid cols={{ base: 1, sm: 2 }} spacing="md">
          {projects.map((p) => (
            <ProjectCard key={p.id} project={p} />
          ))}
        </SimpleGrid>
      )}

      <ProjectFormModal opened={opened} onClose={close} onSaved={(p) => navigate(`/p/${p.id}`)} />
    </Stack>
  )
}

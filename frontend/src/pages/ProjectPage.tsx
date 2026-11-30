import { ActionIcon, Anchor, Badge, Button, Card, Grid, Group, Menu, Skeleton, Stack, Text, ThemeIcon, Title } from '@mantine/core'
import { notifications } from '@mantine/notifications'
import { IconArrowLeft, IconCalendarEvent, IconListDetails, IconDots, IconPencil, IconDoorExit, IconHourglass, IconLock, IconArrowsShuffle, IconRefresh, IconTrash, IconUserPlus } from '@tabler/icons-react'
import { useCallback, useEffect, useRef, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { ApiError } from '../api/client'
import { useApi, useSession } from '../api/context'
import { MIN_MEMBERS_TO_DRAW, type Person, type Project } from '../api/types'
import { ConfirmModal } from '../components/ConfirmModal'
import { GifteeReveal } from '../components/GifteeReveal'
import { MatchesModal } from '../components/MatchesModal'
import { MembersCard } from '../components/MembersCard'
import { ProjectFormModal } from '../components/ProjectFormModal'
import { ShareCard } from '../components/ShareCard'
import { StatusBadge } from '../components/StatusBadge'
import { firstName } from '../i18n/names'
import { useI18n } from '../i18n/useI18n'
import { NotFound } from './NotFound'
import classes from './ProjectPage.module.css'

type Confirm = 'draw' | 'redraw' | 'delete' | 'leave' | null

function InfoCard({ icon, title, text, children }: { icon: React.ReactNode; title: string; text: string; children?: React.ReactNode }) {
  return (
    <Card padding="xl">
      <Stack align="center" ta="center" gap="xs">
        <ThemeIcon variant="light" size={52} radius="xl">
          {icon}
        </ThemeIcon>
        <Text fw={700} fz="lg" mt={4}>
          {title}
        </Text>
        <Text c="dimmed" size="sm" maw={360}>
          {text}
        </Text>
        {children}
      </Stack>
    </Card>
  )
}

export function ProjectPage({ pollMs = 10000 }: { pollMs?: number }) {
  const { id = '' } = useParams()
  const api = useApi()
  const { user } = useSession()
  const navigate = useNavigate()
  const { t, formatDate, formatDay, formatRelativeDay, errorMessage } = useI18n()
  const [editing, setEditing] = useState(false)
  const [removing, setRemoving] = useState<Person | null>(null)
  const [showMatches, setShowMatches] = useState(false)
  const [project, setProject] = useState<Project | null>(null)
  const [missing, setMissing] = useState(false)
  const [busy, setBusy] = useState(false)
  const [confirm, setConfirm] = useState<Confirm>(null)

  // Last draw time we know of, to tell members when the organizer redraws.
  const seenDrawnAt = useRef<string | null>(null)

  const show = useCallback((p: Project) => {
    seenDrawnAt.current = p.drawnAt
    setProject(p)
  }, [])

  const load = useCallback(
    () =>
      api.getProject(id).then(
        (p) => {
          if (seenDrawnAt.current && p.drawnAt && p.drawnAt !== seenDrawnAt.current) {
            notifications.show({ color: 'gold', title: t.project.redrawnTitle, message: t.project.redrawnText })
          }
          show(p)
          return p
        },
        (e: unknown) => {
          // Other errors are transient: the next poll tries again.
          if (e instanceof ApiError && e.status === 404) setMissing(true)
          return null
        },
      ),
    [api, id, show, t],
  )

  useEffect(() => {
    void load()
    const timer = setInterval(() => void load(), pollMs)
    return () => clearInterval(timer)
  }, [load, pollMs])

  const drawn = !!project?.drawnAt

  const run = async (action: () => Promise<Project | void>, success?: string) => {
    setBusy(true)
    try {
      const p = await action()
      if (p) show(p)
      if (success) notifications.show({ color: 'pine', message: success })
    } catch (e) {
      notifications.show({ color: 'red', title: t.common.somethingWrong, message: errorMessage(e) })
    } finally {
      setBusy(false)
      setConfirm(null)
    }
  }

  if (missing) return <NotFound message={t.project.missing} />
  if (!project) {
    return (
      <Stack data-testid="loading">
        <Skeleton h={36} w="60%" />
        <Skeleton h={200} radius="lg" />
      </Stack>
    )
  }

  const shareUrl = `${window.location.origin}/p/${project.id}`
  const count = project.members.length
  const ownerFirst = firstName(project.owner.name)

  const action = (() => {
    if (project.giftee) {
      return (
        <Stack gap="sm">
          <GifteeReveal key={`${project.giftee.id}@${project.drawnAt}`} giftee={project.giftee} />
          {project.isOwner && (
            <Group justify="center" gap="xs">
              <Button
                variant="subtle"
                color="gray"
                size="sm"
                leftSection={<IconListDetails size={16} />}
                onClick={() => setShowMatches(true)}
              >
                {t.project.viewMatches}
              </Button>
              <Button
                variant="subtle"
                color="gray"
                size="sm"
                leftSection={<IconRefresh size={16} />}
                onClick={() => setConfirm('redraw')}
              >
                {t.project.redraw}
              </Button>
            </Group>
          )}
        </Stack>
      )
    }
    if (drawn) {
      return <InfoCard icon={<IconLock size={26} />} title={t.project.closedTitle} text={t.project.closedText} />
    }
    if (!project.isMember) {
      return (
        <InfoCard
          icon={<IconUserPlus size={26} />}
          title={t.project.invitedBy(project.owner.name)}
          text={t.project.joinText}
        >
          <Button size="md" mt="sm" loading={busy} onClick={() => run(() => api.join(id), t.project.joined)}>
            {t.project.join}
          </Button>
        </InfoCard>
      )
    }
    if (project.isOwner) {
      const missingCount = MIN_MEMBERS_TO_DRAW - count
      return (
        <InfoCard
          icon={<IconArrowsShuffle size={26} />}
          title={missingCount > 0 ? t.project.waitingTitle : t.project.readyTitle}
          text={missingCount > 0 ? t.project.inviteMore(missingCount) : t.project.readyText(count)}
        >
          <Button
            size="md"
            mt="sm"
            variant="gradient"
            leftSection={<IconArrowsShuffle size={18} />}
            disabled={missingCount > 0}
            onClick={() => setConfirm('draw')}
          >
            {t.project.draw}
          </Button>
        </InfoCard>
      )
    }
    return (
      <InfoCard
        icon={<IconHourglass size={26} />}
        title={t.project.memberWaitingTitle}
        text={t.project.memberWaitingText(ownerFirst)}
      />
    )
  })()

  const canLeave = project.isMember && !project.isOwner && !drawn

  return (
    <Stack gap="lg">
      <Anchor component={Link} to="/" size="sm" c="dimmed" w="fit-content">
        <Group gap={4}>
          <IconArrowLeft size={16} /> {t.project.back}
        </Group>
      </Anchor>

      <Group justify="space-between" align="flex-start" wrap="nowrap">
        <Stack gap={6} miw={0}>
          <Group gap="sm">
            <Title order={2} lts={-0.5} style={{ wordBreak: 'break-word' }}>
              {project.title}
            </Title>
            <StatusBadge project={project} />
          </Group>
          <Text size="sm" c="dimmed">
            {project.isOwner ? t.project.organizedByYou : t.project.organizedBy(project.owner.name)}
            {project.drawnAt && ` · ${t.project.drawnOn(formatDate(project.drawnAt))}`}
          </Text>
          {project.eventDate ? (
            <Group gap={8} mt={4} wrap="wrap" data-testid="event-date">
              <Group gap={6} c="berry.7" wrap="nowrap">
                <IconCalendarEvent size={18} stroke={1.8} aria-label={t.project.eventDate} />
                <Text fw={600} c="inherit">
                  {formatDay(project.eventDate)}
                </Text>
              </Group>
              <Badge variant="light" color="gold" radius="sm" tt="none" fw={600} c="gold.9">
                {formatRelativeDay(project.eventDate)}
              </Badge>
            </Group>
          ) : (
            project.isOwner && (
              <Anchor component="button" type="button" size="sm" mt={4} w="fit-content" onClick={() => setEditing(true)}>
                <Group gap={6}>
                  <IconCalendarEvent size={16} /> {t.project.addDate}
                </Group>
              </Anchor>
            )
          )}
        </Stack>
        {(project.isOwner || canLeave) && (
          <Menu position="bottom-end" shadow="md">
            <Menu.Target>
              <ActionIcon variant="default" radius="xl" size="lg" aria-label={t.project.options}>
                <IconDots size={18} />
              </ActionIcon>
            </Menu.Target>
            <Menu.Dropdown>
              {project.isOwner && (
                <Menu.Item leftSection={<IconPencil size={16} />} onClick={() => setEditing(true)}>
                  {t.project.edit}
                </Menu.Item>
              )}
              {project.isOwner && drawn && (
                <Menu.Item leftSection={<IconListDetails size={16} />} onClick={() => setShowMatches(true)}>
                  {t.project.viewMatches}
                </Menu.Item>
              )}
              {project.isOwner && drawn && (
                <Menu.Item leftSection={<IconRefresh size={16} />} onClick={() => setConfirm('redraw')}>
                  {t.project.redraw}
                </Menu.Item>
              )}
              {project.isOwner ? (
                <Menu.Item color="red" leftSection={<IconTrash size={16} />} onClick={() => setConfirm('delete')}>
                  {t.project.delete}
                </Menu.Item>
              ) : (
                <Menu.Item color="red" leftSection={<IconDoorExit size={16} />} onClick={() => setConfirm('leave')}>
                  {t.project.leave}
                </Menu.Item>
              )}
            </Menu.Dropdown>
          </Menu>
        )}
      </Group>

      {project.description && (
        <Text style={{ whiteSpace: 'pre-wrap' }} c="dark.5">
          {project.description}
        </Text>
      )}

      <Grid gap="lg">
        <Grid.Col span={{ base: 12, md: 7 }}>{action}</Grid.Col>
        <Grid.Col span={{ base: 12, md: 5 }}>
          <Stack gap="lg">
            {project.isMember && !drawn && <ShareCard url={shareUrl} title={project.title} />}
            <MembersCard
              project={project}
              currentUserId={user.id}
              onRemove={setRemoving}
            />
          </Stack>
        </Grid.Col>
      </Grid>

      {project.isOwner && (
        <Card padding="lg" className={classes.danger}>
          <Group justify="space-between" wrap="wrap" gap="sm">
            <div>
              <Text fw={600}>{t.project.delete}</Text>
              <Text size="sm" c="dimmed">
                {t.project.deleteText}
              </Text>
            </div>
            <Button
              variant="outline"
              color="red"
              leftSection={<IconTrash size={16} />}
              onClick={() => setConfirm('delete')}
            >
              {t.project.delete}
            </Button>
          </Group>
        </Card>
      )}

      {project.isOwner && drawn && (
        <MatchesModal opened={showMatches} onClose={() => setShowMatches(false)} projectId={project.id} />
      )}
      {project.isOwner && (
        <ProjectFormModal
          opened={editing}
          project={project}
          onClose={() => setEditing(false)}
          onSaved={(p) => {
            show(p)
            setEditing(false)
            notifications.show({ color: 'pine', message: t.project.saved })
          }}
        />
      )}
      <ConfirmModal
        opened={removing !== null}
        title={t.project.confirmRemoveTitle(removing?.name ?? '')}
        message={t.project.confirmRemoveText}
        confirmLabel={t.project.confirmRemove}
        color="red"
        loading={busy}
        onClose={() => setRemoving(null)}
        onConfirm={async () => {
          if (!removing) return
          await run(() => api.removeMember(id, removing.id), t.project.removed(removing.name))
          setRemoving(null)
        }}
      />
      <ConfirmModal
        opened={confirm === 'draw'}
        title={t.project.confirmDrawTitle}
        message={t.project.confirmDrawText(count)}
        confirmLabel={t.project.draw}
        loading={busy}
        onClose={() => setConfirm(null)}
        onConfirm={() => run(() => api.draw(id), t.project.drawnSuccess)}
      />
      <ConfirmModal
        opened={confirm === 'redraw'}
        title={t.project.confirmRedrawTitle}
        message={t.project.confirmRedrawText}
        confirmLabel={t.project.confirmRedraw}
        loading={busy}
        onClose={() => setConfirm(null)}
        onConfirm={() => run(() => api.redraw(id), t.project.redrawnSuccess)}
      />
      <ConfirmModal
        opened={confirm === 'delete'}
        title={t.project.confirmDeleteTitle}
        message={t.project.confirmDeleteText(project.title, count)}
        confirmLabel={t.project.confirmDelete}
        color="red"
        loading={busy}
        onClose={() => setConfirm(null)}
        onConfirm={() => run(() => api.deleteProject(id).then(() => navigate('/')))}
      />
      <ConfirmModal
        opened={confirm === 'leave'}
        title={t.project.confirmLeaveTitle}
        message={t.project.confirmLeaveText}
        confirmLabel={t.project.confirmLeave}
        color="red"
        loading={busy}
        onClose={() => setConfirm(null)}
        onConfirm={() => run(() => api.leave(id))}
      />
    </Stack>
  )
}

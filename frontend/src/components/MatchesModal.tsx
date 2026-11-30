import { Alert, Center, Group, Loader, Modal, Table, Text } from '@mantine/core'
import { IconArrowRight } from '@tabler/icons-react'
import { useEffect, useState } from 'react'
import { useApi } from '../api/context'
import type { Match } from '../api/types'
import { useI18n } from '../i18n/useI18n'
import { PersonAvatar } from './PersonAvatar'

interface Props {
  opened: boolean
  onClose: () => void
  projectId: string
}

/** The organizer's view of the whole draw. */
export function MatchesModal({ opened, onClose, projectId }: Props) {
  const { t } = useI18n()
  return (
    <Modal
      opened={opened}
      onClose={onClose}
      title={t.matches.title}
      size="lg"
      closeButtonProps={{ 'aria-label': t.common.close }}
    >
      {/* Mounted on each opening, so it always shows the current draw. */}
      <MatchesTable projectId={projectId} />
    </Modal>
  )
}

type State = { status: 'loading' } | { status: 'ready'; matches: Match[] } | { status: 'error'; message: string }

function MatchesTable({ projectId }: { projectId: string }) {
  const api = useApi()
  const { t, errorMessage } = useI18n()
  const [state, setState] = useState<State>({ status: 'loading' })

  useEffect(() => {
    let current = true
    api.matches(projectId).then(
      (matches) => current && setState({ status: 'ready', matches }),
      (e: unknown) => current && setState({ status: 'error', message: errorMessage(e) }),
    )
    return () => {
      current = false
    }
  }, [api, projectId, errorMessage])

  if (state.status === 'loading') {
    return (
      <Center py="xl">
        <Loader type="dots" aria-label={t.common.loading} />
      </Center>
    )
  }
  if (state.status === 'error') {
    return <Alert color="red">{state.message}</Alert>
  }
  return (
    <>
      <Text size="sm" c="dimmed" mb="md">
        {t.matches.intro}
      </Text>
      <Table striped highlightOnHover verticalSpacing="sm" aria-label={t.matches.title}>
        <Table.Thead>
          <Table.Tr>
            <Table.Th>{t.matches.giver}</Table.Th>
            <Table.Th w={32} aria-hidden />
            <Table.Th>{t.matches.receiver}</Table.Th>
          </Table.Tr>
        </Table.Thead>
        <Table.Tbody>
          {state.matches.map(({ giver, receiver }) => (
            <Table.Tr key={giver.id}>
              <Table.Td>
                <Group gap="xs" wrap="nowrap">
                  <PersonAvatar person={giver} size={28} />
                  <Text size="sm" fw={500}>
                    {giver.name}
                  </Text>
                </Group>
              </Table.Td>
              <Table.Td c="berry.6">
                <IconArrowRight size={16} aria-hidden />
              </Table.Td>
              <Table.Td>
                <Group gap="xs" wrap="nowrap">
                  <PersonAvatar person={receiver} size={28} />
                  <Text size="sm" fw={500}>
                    {receiver.name}
                  </Text>
                </Group>
              </Table.Td>
            </Table.Tr>
          ))}
        </Table.Tbody>
      </Table>
    </>
  )
}

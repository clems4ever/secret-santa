import { Button, Group, Modal, Text } from '@mantine/core'
import { useI18n } from '../i18n/useI18n'

interface Props {
  opened: boolean
  title: string
  message: string
  confirmLabel: string
  color?: string
  loading?: boolean
  onConfirm: () => void
  onClose: () => void
}

export function ConfirmModal({ opened, title, message, confirmLabel, color, loading, onConfirm, onClose }: Props) {
  const { t } = useI18n()
  return (
    <Modal opened={opened} onClose={onClose} title={title} size="sm" closeButtonProps={{ 'aria-label': t.common.close }}>
      <Text size="sm" c="dimmed">
        {message}
      </Text>
      <Group justify="flex-end" mt="lg">
        <Button variant="subtle" color="gray" onClick={onClose}>
          {t.common.cancel}
        </Button>
        <Button color={color} onClick={onConfirm} loading={loading}>
          {confirmLabel}
        </Button>
      </Group>
    </Modal>
  )
}

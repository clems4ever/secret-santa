import { Button, Group, Modal, Stack, Textarea, TextInput } from '@mantine/core'
import { useState, type FormEvent } from 'react'
import { useApi } from '../api/context'
import type { Project } from '../api/types'
import { useI18n } from '../i18n/I18nProvider'

interface Props {
  opened: boolean
  onClose: () => void
  onCreated: (p: Project) => void
}

export function CreateProjectModal({ opened, onClose, onCreated }: Props) {
  const api = useApi()
  const { t, errorMessage } = useI18n()
  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    if (!title.trim()) {
      setError(t.create.titleRequired)
      return
    }
    setSaving(true)
    try {
      const p = await api.createProject({ title: title.trim(), description: description.trim() })
      setTitle('')
      setDescription('')
      setError(null)
      onCreated(p)
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setSaving(false)
    }
  }

  return (
    <Modal opened={opened} onClose={onClose} title={t.create.title} size="md">
      <form onSubmit={submit} noValidate>
        <Stack>
          <TextInput
            label={t.create.titleLabel}
            placeholder={t.create.titlePlaceholder}
            value={title}
            onChange={(e) => setTitle(e.currentTarget.value)}
            error={error}
            maxLength={80}
            data-autofocus
            required
          />
          <Textarea
            label={t.create.descriptionLabel}
            placeholder={t.create.descriptionPlaceholder}
            value={description}
            onChange={(e) => setDescription(e.currentTarget.value)}
            autosize
            minRows={3}
            maxRows={6}
            maxLength={1000}
          />
          <Group justify="flex-end" mt="xs">
            <Button variant="subtle" color="gray" onClick={onClose}>
              {t.common.cancel}
            </Button>
            <Button type="submit" loading={saving}>
              {t.create.submit}
            </Button>
          </Group>
        </Stack>
      </form>
    </Modal>
  )
}

import { Button, Group, Modal, Stack, Textarea, TextInput } from '@mantine/core'
import { DatePickerInput } from '@mantine/dates'
import { IconCalendarEvent } from '@tabler/icons-react'
import { useState, type FormEvent } from 'react'
import { useApi } from '../api/context'
import type { Project, ProjectDetails } from '../api/types'
import { toDayString } from '../i18n/dates'
import { useI18n } from '../i18n/useI18n'

interface Props {
  opened: boolean
  onClose: () => void
  onSaved: (p: Project) => void
  /** The project to edit; omit to create a new one. */
  project?: Project
}

const empty: ProjectDetails = { title: '', description: '', eventDate: null }

export function ProjectFormModal({ opened, onClose, onSaved, project }: Props) {
  const { t } = useI18n()
  // The modal unmounts its content when closed, so the form starts from the
  // project's current details every time it opens.
  return (
    <Modal
      opened={opened}
      onClose={onClose}
      title={project ? t.create.editTitle : t.create.title}
      size="md"
      closeButtonProps={{ 'aria-label': t.common.close }}
    >
      <ProjectForm project={project} onClose={onClose} onSaved={onSaved} />
    </Modal>
  )
}

function ProjectForm({ onClose, onSaved, project }: Omit<Props, 'opened'>) {
  const api = useApi()
  const { t, errorMessage } = useI18n()
  const [form, setForm] = useState<ProjectDetails>(() =>
    project ? { title: project.title, description: project.description, eventDate: project.eventDate } : empty,
  )
  const [error, setError] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)
  const [today] = useState(() => toDayString(new Date()))

  const set = (patch: Partial<ProjectDetails>) => setForm((f) => ({ ...f, ...patch }))

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    if (!form.title.trim()) {
      setError(t.create.titleRequired)
      return
    }
    setSaving(true)
    try {
      const details = { ...form, title: form.title.trim(), description: form.description.trim() }
      onSaved(await (project ? api.updateProject(project.id, details) : api.createProject(details)))
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setSaving(false)
    }
  }

  return (
    <form onSubmit={submit} noValidate>
        <Stack>
          <TextInput
            label={t.create.titleLabel}
            placeholder={t.create.titlePlaceholder}
            value={form.title}
            onChange={(e) => set({ title: e.currentTarget.value })}
            error={error}
            maxLength={80}
            data-autofocus
            required
          />
          <DatePickerInput
            label={t.create.dateLabel}
            placeholder={t.create.datePlaceholder}
            value={form.eventDate}
            onChange={(v) => set({ eventDate: v })}
            leftSection={<IconCalendarEvent size={18} stroke={1.6} />}
            valueFormat="dddd D MMMM YYYY"
            minDate={today}
            clearable
            popoverProps={{ withinPortal: true }}
          />
          <Textarea
            label={t.create.descriptionLabel}
            placeholder={t.create.descriptionPlaceholder}
            value={form.description}
            onChange={(e) => set({ description: e.currentTarget.value })}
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
              {project ? t.create.save : t.create.submit}
            </Button>
          </Group>
        </Stack>
    </form>
  )
}

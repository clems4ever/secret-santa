import { Badge } from '@mantine/core'
import type { Project } from '../api/types'
import { useI18n } from '../i18n/I18nProvider'

export function StatusBadge({ project }: { project: Project }) {
  const { t } = useI18n()
  return project.drawnAt ? (
    <Badge color="pine" variant="light">
      {t.status.drawn}
    </Badge>
  ) : (
    <Badge color="berry" variant="light">
      {t.status.open}
    </Badge>
  )
}

import { Group, Text, ThemeIcon } from '@mantine/core'
import { IconGift } from '@tabler/icons-react'
import { displayFont } from '../theme'

export function Logo({ size = 'md', inverted = false }: { size?: 'md' | 'lg'; inverted?: boolean }) {
  const lg = size === 'lg'
  return (
    <Group gap={lg ? 'sm' : 10} wrap="nowrap">
      <ThemeIcon variant="gradient" size={lg ? 50 : 36} radius={lg ? 'lg' : 'md'} style={{ boxShadow: '0 4px 14px rgba(224,49,80,.35)' }}>
        <IconGift size={lg ? 28 : 20} stroke={1.8} />
      </ThemeIcon>
      <Text ff={displayFont} fw={700} fz={lg ? 28 : 21} lts={-0.2} c={inverted ? 'white' : undefined}>
        Secret Santa
      </Text>
    </Group>
  )
}

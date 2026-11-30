import { Box, Button, Stack, Text } from '@mantine/core'
import { IconEye, IconEyeOff } from '@tabler/icons-react'
import { useState } from 'react'
import type { Person } from '../api/types'
import { useI18n } from '../i18n/I18nProvider'
import { displayFont } from '../theme'
import { Confetti } from './festive/Confetti'
import { Present } from './festive/Present'
import { Snowfall } from './festive/Snowfall'
import { PersonAvatar } from './PersonAvatar'
import classes from './GifteeReveal.module.css'

export function GifteeReveal({ giftee }: { giftee: Person }) {
  const { t } = useI18n()
  const [revealed, setRevealed] = useState(false)
  const [reveals, setReveals] = useState(0)

  const toggle = () => {
    if (!revealed) setReveals((n) => n + 1)
    setRevealed(!revealed)
  }

  return (
    <Box className={classes.card} p={{ base: 'xl', sm: 40 }}>
      <Snowfall count={24} />
      <div className={classes.ribbon} aria-hidden="true" />
      {revealed && <Confetti key={reveals} />}
      <Stack align="center" ta="center" gap="md" pos="relative">
        <Text tt="uppercase" fz="xs" fw={700} lts={1.8} c="gold.3">
          {t.reveal.label}
        </Text>
        {revealed ? (
          <Stack align="center" gap="xs" className={classes.pop}>
            <PersonAvatar person={giftee} size={92} radius={999} className={classes.avatar} />
            <Text ff={displayFont} fz={{ base: 30, sm: 36 }} fw={700} lh={1.1} data-testid="giftee-name">
              {giftee.name}
            </Text>
            <Text size="sm" opacity={0.85}>
              {t.reveal.secret}
            </Text>
          </Stack>
        ) : (
          <Stack align="center" gap="xs">
            <Present size={104} />
            <Text ff={displayFont} fz={{ base: 24, sm: 28 }} fw={700}>
              {t.reveal.drawn}
            </Text>
          </Stack>
        )}
        <Button
          variant="white"
          color="berry"
          size="md"
          leftSection={revealed ? <IconEyeOff size={18} /> : <IconEye size={18} />}
          onClick={toggle}
          className={classes.button}
        >
          {revealed ? t.reveal.hide : t.reveal.unwrap}
        </Button>
      </Stack>
    </Box>
  )
}

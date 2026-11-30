import { Anchor, Box, Container, Group, Menu, Text, UnstyledButton } from '@mantine/core'
import { IconChevronDown, IconLogout } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'
import { useSession } from '../api/context'
import { useI18n } from '../i18n/I18nProvider'
import { LanguageSwitch } from '../i18n/LanguageSwitch'
import { Snowfall } from './festive/Snowfall'
import { StringLights } from './festive/StringLights'
import { Logo } from './Logo'
import { PersonAvatar } from './PersonAvatar'
import classes from './Layout.module.css'

export function Layout({ children }: { children: ReactNode }) {
  const { user, signOut } = useSession()
  const { t } = useI18n()
  return (
    <>
      <Box component="header" className={classes.header}>
        <Snowfall count={18} />
        <Container size="md" h="100%" pos="relative">
          <Group justify="space-between" h="100%" wrap="nowrap">
            <Anchor component={Link} to="/" underline="never" aria-label={t.layout.home}>
              <Logo inverted />
            </Anchor>
            <Group gap="sm" wrap="nowrap">
            <LanguageSwitch variant="dark" />
            <Menu position="bottom-end" width={220} shadow="md">
              <Menu.Target>
                <UnstyledButton className={classes.user} aria-label={t.layout.accountMenu}>
                  <Group gap={8} wrap="nowrap">
                    <PersonAvatar person={user} size={32} className={classes.avatar} />
                    <Text fw={500} size="sm" visibleFrom="xs" maw={160} truncate c="white">
                      {user.name}
                    </Text>
                    <IconChevronDown size={14} color="white" />
                  </Group>
                </UnstyledButton>
              </Menu.Target>
              <Menu.Dropdown>
                <Menu.Label>{user.email}</Menu.Label>
                <Menu.Item leftSection={<IconLogout size={16} />} onClick={signOut}>
                  {t.layout.signOut}
                </Menu.Item>
              </Menu.Dropdown>
            </Menu>
            </Group>
          </Group>
        </Container>
        <StringLights />
      </Box>
      <Container size="md" pt={{ base: 36, sm: 52 }} pb="xl" component="main">
        {children}
      </Container>
    </>
  )
}

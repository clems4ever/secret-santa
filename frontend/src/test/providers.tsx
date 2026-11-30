import { MantineProvider } from '@mantine/core'
import { Notifications } from '@mantine/notifications'
import type { ReactNode } from 'react'
import { I18nProvider } from '../i18n/I18nProvider'
import { theme } from '../theme'

// env="test" disables transitions and portals so content renders synchronously.
export function MantineForTests({ children }: { children: ReactNode }) {
  return (
    <MantineProvider theme={theme} env="test">
      <Notifications />
      {children}
    </MantineProvider>
  )
}

/** For components rendered on their own: adds an English I18nProvider. */
export function TestProviders({ children }: { children: ReactNode }) {
  return (
    <MantineForTests>
      <I18nProvider initial="en">{children}</I18nProvider>
    </MantineForTests>
  )
}

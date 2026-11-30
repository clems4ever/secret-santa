import { MantineProvider } from '@mantine/core'
import { Notifications } from '@mantine/notifications'
import { render } from '@testing-library/react'
import type { ReactNode } from 'react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { App } from '../App'
import type { Api } from '../api/client'
import { I18nProvider } from '../i18n/I18nProvider'
import { theme } from '../theme'

// env="test" disables transitions and portals so content renders synchronously.
export function TestProviders({ children }: { children: ReactNode }) {
  return (
    <MantineProvider theme={theme} env="test">
      <Notifications />
      <I18nProvider initial="en">{children}</I18nProvider>
    </MantineProvider>
  )
}

export function renderApp(api: Api, path = '/') {
  return render(
    <TestProviders>
      <MemoryRouter initialEntries={[path]}>
        <App api={api} />
      </MemoryRouter>
    </TestProviders>,
  )
}

export function renderRoute(element: ReactNode, path: string, pattern: string) {
  return render(
    <TestProviders>
      <MemoryRouter initialEntries={[path]}>
        <Routes>
          <Route path={pattern} element={element} />
          <Route path="/" element={<div>home</div>} />
        </Routes>
      </MemoryRouter>
    </TestProviders>,
  )
}

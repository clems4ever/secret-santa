import { render } from '@testing-library/react'
import type { ReactNode } from 'react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { App } from '../App'
import type { Api } from '../api/client'
import { MantineForTests, TestProviders } from './providers'

export function renderApp(api: Api, path = '/') {
  // App brings its own I18nProvider; nesting a second one would make both
  // fight over <html lang>.
  return render(
    <MantineForTests>
      <MemoryRouter initialEntries={[path]}>
        <App api={api} />
      </MemoryRouter>
    </MantineForTests>,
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

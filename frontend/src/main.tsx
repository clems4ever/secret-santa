import '@fontsource-variable/inter'
import '@fontsource-variable/fraunces'
import '@mantine/core/styles.css'
import '@mantine/notifications/styles.css'
import '@mantine/dates/styles.css'
import './global.css'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
import { HttpApi } from './api/client'
import { App } from './App'
import { Providers } from './Providers'

const api = new HttpApi((input, init) => fetch(input, init))

const root = document.getElementById('root')
if (!root) throw new Error('missing #root element')

createRoot(root).render(
  <StrictMode>
    <Providers>
      <BrowserRouter>
        <App api={api} />
      </BrowserRouter>
    </Providers>
  </StrictMode>,
)

import { Center, Loader } from '@mantine/core'
import { useCallback, useEffect, useMemo, useState } from 'react'
import { Route, Routes } from 'react-router-dom'
import type { Api } from './api/client'
import { ApiContext, SessionContext } from './api/context'
import type { User } from './api/types'
import { Layout } from './components/Layout'
import { I18nProvider } from './i18n/I18nProvider'
import { initialLanguage } from './i18n/language'
import type { Language } from './i18n/messages'
import { Dashboard } from './pages/Dashboard'
import { Landing } from './pages/Landing'
import { NotFound } from './pages/NotFound'
import { ProjectPage } from './pages/ProjectPage'

type Boot = { status: 'loading' } | { status: 'ready'; user: User | null; language: Language }

export function App({ api }: { api: Api }) {
  const [boot, setBoot] = useState<Boot>({ status: 'loading' })

  useEffect(() => {
    Promise.all([
      api.config().then((c) => c.defaultLanguage, () => undefined),
      api.me().catch(() => null),
    ]).then(([defaultLanguage, user]) =>
      setBoot({ status: 'ready', user, language: initialLanguage(defaultLanguage) }),
    )
  }, [api])

  const signOut = useCallback(() => {
    api.logout().finally(() => setBoot((b) => (b.status === 'ready' ? { ...b, user: null } : b)))
  }, [api])

  const session = useMemo(
    () => (boot.status === 'ready' && boot.user ? { user: boot.user, signOut } : null),
    [boot, signOut],
  )

  if (boot.status === 'loading') {
    return (
      <Center h="100vh">
        <Loader type="dots" aria-label="Loading" />
      </Center>
    )
  }

  return (
    <ApiContext.Provider value={api}>
      <I18nProvider initial={boot.language}>
        {session ? (
          <SessionContext.Provider value={session}>
            <Layout>
              <Routes>
                <Route path="/" element={<Dashboard />} />
                <Route path="/p/:id" element={<ProjectPage />} />
                <Route path="*" element={<NotFound />} />
              </Routes>
            </Layout>
          </SessionContext.Provider>
        ) : (
          <Routes>
            <Route path="/p/:id" element={<Landing invited />} />
            <Route path="*" element={<Landing />} />
          </Routes>
        )}
      </I18nProvider>
    </ApiContext.Provider>
  )
}

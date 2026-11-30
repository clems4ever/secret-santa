import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { ApiContext, SessionContext, useApi, useSession } from './api/context'
import { render } from '@testing-library/react'
import { FakeApi } from './test/fakeApi'
import { renderApp } from './test/render'

describe('App', () => {
  it('shows the landing page when signed out', async () => {
    renderApp(new FakeApi(null))
    expect(screen.getByLabelText('Loading')).toBeInTheDocument()
    const link = await screen.findByRole('link', { name: /continue with google/i })
    expect(link).toHaveAttribute('href', '/auth/login?next=%2F')
    expect(screen.getByText('Gift exchanges, made merry')).toBeInTheDocument()
  })

  it('shows an invitation when opening a shared link signed out', async () => {
    renderApp(new FakeApi(null), '/p/abc')
    expect(await screen.findByText("You're invited!")).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /continue with google/i })).toHaveAttribute(
      'href',
      '/auth/login?next=%2Fp%2Fabc',
    )
  })

  it('treats a failing session check as signed out', async () => {
    const api = new FakeApi()
    api.failNext = new Error('network')
    renderApp(api)
    expect(await screen.findByRole('link', { name: /continue with google/i })).toBeInTheDocument()
  })

  it('signs out from the account menu', async () => {
    renderApp(new FakeApi())
    await userEvent.click(await screen.findByRole('button', { name: 'Account menu' }))
    expect(await screen.findByText('alice@example.com')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('menuitem', { name: /sign out/i }))
    expect(await screen.findByRole('link', { name: /continue with google/i })).toBeInTheDocument()
  })

  it('shows a not found page for unknown routes', async () => {
    renderApp(new FakeApi(), '/nope')
    expect(await screen.findByText('Nothing here')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('link', { name: /back to my groups/i }))
    await waitFor(() => expect(screen.getByText('Your Secret Santas')).toBeInTheDocument())
  })

  it('context hooks require providers', () => {
    const Bad = ({ hook }: { hook: () => unknown }) => {
      hook()
      return null
    }
    expect(() => render(<Bad hook={useApi} />)).toThrow('ApiContext missing')
    expect(() => render(<Bad hook={useSession} />)).toThrow('SessionContext missing')
    expect(ApiContext).toBeDefined()
    expect(SessionContext).toBeDefined()
  })
})

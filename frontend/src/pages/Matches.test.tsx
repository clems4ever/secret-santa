import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { ApiError } from '../api/client'
import { messages } from '../i18n/messages'
import { alice, bob, carla, FakeApi } from '../test/fakeApi'
import { renderApp } from '../test/render'

const dave = { id: 'd', name: 'Dave Lee', email: 'dave@example.com' }

/** Reads the table as "giver → receiver" lines. */
function tableRows(table: HTMLElement): string[] {
  return within(table)
    .getAllByRole('row')
    .slice(1)
    .map((row) => {
      const [giver, , receiver] = within(row).getAllByRole('cell')
      return `${giver?.textContent?.replace(/^[A-Z]{2}/, '')} → ${receiver?.textContent?.replace(/^[A-Z]{2}/, '')}`
    })
}

async function openTable(button = /view all matches/i, table = 'All matches') {
  await userEvent.click(await screen.findByRole('button', { name: button }))
  return screen.findByRole('table', { name: table })
}

describe('Organizer matches table', () => {
  it('shows who gives to whom, sorted by giver', async () => {
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party', [bob, carla, dave])
    await api.draw(id) // a→b, b→c, c→d, d→a
    renderApp(api, `/p/${id}`)
    const table = await openTable()
    expect(tableRows(table)).toEqual(['Alice M. → Bob C.', 'Bob C. → Carla G.', 'Carla G. → Dave L.', 'Dave L. → Alice M.'])
    expect(screen.getByText(/This includes who gifts you/)).toBeInTheDocument()
    // Same check as on the day: one line per member, nobody gifted twice.
    const receivers = tableRows(table).map((r) => r.split(' → ')[1])
    expect(new Set(receivers).size).toBe(4)
  })

  it('can be opened again and shows the current draw after a redraw', async () => {
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party', [bob, carla])
    await api.draw(id)
    renderApp(api, `/p/${id}`)
    expect(tableRows(await openTable())).toContain('Alice M. → Bob C.')
    await userEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Close' }))
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())

    await userEvent.click(screen.getByRole('button', { name: /redraw names/i }))
    await userEvent.click(within(await screen.findByRole('dialog')).getByRole('button', { name: 'Redraw' }))
    await screen.findByText('Names redrawn! Everyone has a new match.')
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())

    expect(tableRows(await openTable())).toContain('Alice M. → Carla G.')
  })

  it('is also in the group menu', async () => {
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party', [bob, carla])
    await api.draw(id)
    renderApp(api, `/p/${id}`)
    await userEvent.click(await screen.findByRole('button', { name: 'Group options' }))
    await userEvent.click(await screen.findByRole('menuitem', { name: /view all matches/i }))
    expect(await screen.findByRole('table', { name: 'All matches' })).toBeInTheDocument()
  })

  it('shows an error when the table cannot be loaded', async () => {
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party', [bob, carla])
    await api.draw(id)
    renderApp(api, `/p/${id}`)
    await screen.findByRole('button', { name: /view all matches/i })
    api.failNext = new ApiError(403, 'only the organizer can do that', 'forbidden')
    await userEvent.click(screen.getByRole('button', { name: /view all matches/i }))
    expect(await screen.findByText('Only the organizer can do that.')).toBeInTheDocument()
    expect(screen.queryByRole('table')).not.toBeInTheDocument()
  })

  it('is not offered before the draw or to other members', async () => {
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party', [bob, carla])
    const { unmount } = renderApp(api, `/p/${id}`)
    await screen.findByText('Ready to draw')
    expect(screen.queryByRole('button', { name: /view all matches/i })).not.toBeInTheDocument()
    unmount()

    await api.draw(id)
    api.user = bob
    renderApp(api, `/p/${id}`)
    await screen.findByText('Names have been drawn!')
    expect(screen.queryByRole('button', { name: /view all matches/i })).not.toBeInTheDocument()
    await expect(api.matches(id)).rejects.toMatchObject({ status: 403 })
  })

  it('is translated', async () => {
    const api = new FakeApi(alice)
    api.defaultLanguage = 'fr'
    const id = api.seed(alice, 'Fête', [bob, carla])
    await api.draw(id)
    renderApp(api, `/p/${id}`)
    const table = await openTable(/voir tout le tirage/i, messages.fr.matches.title)
    expect(within(table).getByRole('columnheader', { name: 'Offre un cadeau' })).toBeInTheDocument()
    expect(tableRows(table)).toContain('Alice M. → Bob C.')
  })
})

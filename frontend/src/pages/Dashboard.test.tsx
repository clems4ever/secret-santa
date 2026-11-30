import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { alice, bob, carla, FakeApi } from '../test/fakeApi'
import { renderApp } from '../test/render'

describe('Dashboard', () => {
  it('shows an empty state and creates a group', async () => {
    const api = new FakeApi()
    renderApp(api)
    expect(await screen.findByText('Hi Alice')).toBeInTheDocument()
    await userEvent.click(await screen.findByRole('button', { name: /new group/i }))

    const dialog = await screen.findByRole('dialog')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Create group' }))
    expect(await within(dialog).findByText('Give your group a name')).toBeInTheDocument()

    await userEvent.type(within(dialog).getByLabelText(/title/i), 'Family 2026')
    await userEvent.type(within(dialog).getByLabelText(/description/i), 'Budget 30')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Create group' }))

    expect(await screen.findByRole('heading', { name: 'Family 2026' })).toBeInTheDocument()
    expect(screen.getByText('Budget 30')).toBeInTheDocument()
    expect(screen.getByLabelText('Invite link')).toHaveValue(`${window.location.origin}/p/p1`)
  })

  it('shows creation errors and can be cancelled', async () => {
    const api = new FakeApi()
    renderApp(api)
    await userEvent.click(await screen.findByRole('button', { name: /new group/i }))
    const dialog = await screen.findByRole('dialog')
    await userEvent.type(within(dialog).getByLabelText(/title/i), 'X')
    api.failNext = new Error('invalid input')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Create group' }))
    expect(await within(dialog).findByText('invalid input')).toBeInTheDocument()
    await userEvent.click(within(dialog).getByRole('button', { name: 'Cancel' }))
    expect(api.projects.size).toBe(0)
  })

  it('lists groups with their status', async () => {
    const api = new FakeApi()
    api.seed(alice, 'Open group', [bob])
    const drawn = api.seed(bob, 'Drawn group', [alice, carla], 'Fun times')
    await api.draw(drawn)
    api.seed(bob, 'Not mine')
    renderApp(api)

    const open = (await screen.findByText('Open group')).closest('a')!
    expect(open).toHaveAttribute('href', '/p/p1')
    expect(within(open).getByText('Open')).toBeInTheDocument()
    expect(within(open).getByText('2 members')).toBeInTheDocument()
    expect(within(open).getByText('No description')).toBeInTheDocument()

    const closed = screen.getByText('Drawn group').closest('a')!
    expect(within(closed).getByText('Names drawn')).toBeInTheDocument()
    expect(within(closed).getByText('Fun times')).toBeInTheDocument()
    expect(screen.queryByText('Not mine')).not.toBeInTheDocument()
  })

  it('shows singular member count and load errors', async () => {
    const api = new FakeApi()
    api.seed(alice, 'Solo')
    renderApp(api)
    expect(await screen.findByText('1 member')).toBeInTheDocument()

    const failing = new FakeApi()
    failing.listProjects = () => Promise.reject(new Error('db down'))
    renderApp(failing)
    expect(await screen.findByText('db down')).toBeInTheDocument()
  })
})

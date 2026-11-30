import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { alice, bob, carla, FakeApi } from '../test/fakeApi'
import { renderApp } from '../test/render'

// Only fake the clock: timers stay real so the UI behaves normally.
beforeEach(() => {
  vi.useFakeTimers({ toFake: ['Date'] })
  vi.setSystemTime(new Date(2026, 11, 1, 10, 0))
})
afterEach(() => vi.useRealTimers())

describe('Event date', () => {
  it('can be picked when creating a group', async () => {
    const api = new FakeApi(alice)
    renderApp(api)
    await userEvent.click(await screen.findByRole('button', { name: /new group/i }))
    const dialog = await screen.findByRole('dialog')
    await userEvent.type(within(dialog).getByLabelText(/title/i), 'Office party')
    await userEvent.click(within(dialog).getByLabelText('Event date'))
    // Past days can't be picked.
    expect(await screen.findByRole('button', { name: '30 November 2026' })).toBeDisabled()
    await userEvent.click(screen.getByRole('button', { name: '19 December 2026' }))
    await userEvent.click(within(dialog).getByRole('button', { name: 'Create group' }))

    const date = await screen.findByTestId('event-date')
    expect(date).toHaveTextContent('Saturday, December 19, 2026')
    expect(date).toHaveTextContent('In 18 days')
    expect(api.projects.get('p1')!.eventDate).toBe('2026-12-19')
  })

  it('is optional', async () => {
    const api = new FakeApi(alice)
    renderApp(api)
    await userEvent.click(await screen.findByRole('button', { name: /new group/i }))
    const dialog = await screen.findByRole('dialog')
    await userEvent.type(within(dialog).getByLabelText(/title/i), 'No date yet')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Create group' }))
    expect(await screen.findByRole('button', { name: /add a date/i })).toBeInTheDocument()
    expect(screen.queryByTestId('event-date')).not.toBeInTheDocument()
    expect(api.projects.get('p1')!.eventDate).toBeNull()
  })

  it('shows on group cards', async () => {
    const api = new FakeApi(alice)
    api.seed(alice, 'Dated', [], '', '2026-12-02')
    api.seed(alice, 'Undated')
    renderApp(api)
    const card = await screen.findByTestId('card-date')
    expect(card).toHaveTextContent('Wed, Dec 2')
    expect(card).toHaveTextContent('Tomorrow')
    expect(screen.getAllByTestId('card-date')).toHaveLength(1)
  })

  it('lets the organizer edit the details, even after the draw', async () => {
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party', [bob, carla], 'Budget 20', '2026-12-19')
    await api.draw(id)
    renderApp(api, `/p/${id}`)
    await screen.findByTestId('event-date')

    await userEvent.click(screen.getByRole('button', { name: 'Group options' }))
    await userEvent.click(await screen.findByRole('menuitem', { name: /edit details/i }))
    const dialog = await screen.findByRole('dialog', { name: 'Edit group' })
    const title = within(dialog).getByLabelText(/title/i)
    expect(title).toHaveValue('Party')
    expect(within(dialog).getByLabelText(/description/i)).toHaveValue('Budget 20')
    expect(within(dialog).getByLabelText('Event date')).toHaveTextContent('Saturday 19 December 2026')

    await userEvent.clear(title)
    await userEvent.type(title, 'Family party')
    await userEvent.click(within(dialog).getByLabelText('Event date'))
    await userEvent.click(await screen.findByRole('button', { name: '24 December 2026' }))
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save changes' }))

    expect(await screen.findByText('Changes saved')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Family party' })).toBeInTheDocument()
    expect(screen.getByTestId('event-date')).toHaveTextContent('Thursday, December 24, 2026')
    expect(api.projects.get(id)!.drawnAt).not.toBeNull()
    expect(api.projects.get(id)!.assignments).toEqual({ a: 'b', b: 'c', c: 'a' })
  })

  it('can be removed again', async () => {
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party', [], '', '2026-12-19')
    renderApp(api, `/p/${id}`)
    await screen.findByTestId('event-date')
    await userEvent.click(screen.getByRole('button', { name: 'Group options' }))
    await userEvent.click(await screen.findByRole('menuitem', { name: /edit details/i }))
    const dialog = await screen.findByRole('dialog', { name: 'Edit group' })
    const clear = dialog.querySelector('.mantine-InputClearButton-root, [data-clear], button[aria-label="Clear"]') as HTMLElement
    expect(clear).not.toBeNull()
    await userEvent.click(clear)
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save changes' }))
    expect(await screen.findByRole('button', { name: /add a date/i })).toBeInTheDocument()
    expect(api.projects.get(id)!.eventDate).toBeNull()
  })

  it('can be added to an existing group from the page', async () => {
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party')
    renderApp(api, `/p/${id}`)
    await userEvent.click(await screen.findByRole('button', { name: /add a date/i }))
    const dialog = await screen.findByRole('dialog', { name: 'Edit group' })
    await userEvent.click(within(dialog).getByLabelText('Event date'))
    await userEvent.click(await screen.findByRole('button', { name: '2 December 2026' }))
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save changes' }))
    expect(await screen.findByTestId('event-date')).toHaveTextContent('Tomorrow')
  })

  it('keeps the dialog open with the error when saving fails', async () => {
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party')
    renderApp(api, `/p/${id}`)
    await userEvent.click(await screen.findByRole('button', { name: /add a date/i }))
    const dialog = await screen.findByRole('dialog', { name: 'Edit group' })
    const title = within(dialog).getByLabelText(/title/i)
    await userEvent.clear(title)
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save changes' }))
    expect(await within(dialog).findByText('Give your group a name')).toBeInTheDocument()
    await userEvent.type(title, 'X')
    api.failNext = new (await import('../api/client')).ApiError(400, 'invalid input', 'invalid')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save changes' }))
    expect(await within(dialog).findByText(/Please check the title/)).toBeInTheDocument()
    await userEvent.click(within(dialog).getByRole('button', { name: 'Cancel' }))
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
    expect(screen.getByRole('heading', { name: 'Party' })).toBeInTheDocument()
  })

  it('is visible to members, who cannot edit it', async () => {
    const api = new FakeApi(bob)
    const id = api.seed(alice, 'Party', [bob], '', '2026-12-19')
    renderApp(api, `/p/${id}`)
    expect(await screen.findByTestId('event-date')).toHaveTextContent('Saturday, December 19, 2026')
    await userEvent.click(screen.getByRole('button', { name: 'Group options' }))
    await screen.findByRole('menuitem', { name: /leave group/i })
    expect(screen.queryByRole('menuitem', { name: /edit/i })).not.toBeInTheDocument()

    const undated = api.seed(alice, 'Undated', [bob])
    renderApp(api, `/p/${undated}`)
    await screen.findByRole('heading', { name: 'Undated' })
    expect(screen.queryByRole('button', { name: /add a date/i })).not.toBeInTheDocument()
  })

  it('is shown in French', async () => {
    const api = new FakeApi(alice)
    api.defaultLanguage = 'fr'
    const id = api.seed(alice, 'Fête', [], '', '2026-12-19')
    renderApp(api, `/p/${id}`)
    const date = await screen.findByTestId('event-date')
    expect(date).toHaveTextContent('Samedi 19 décembre 2026')
    expect(date).toHaveTextContent('Dans 18 jours')
  })
})

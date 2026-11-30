import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../api/client'
import { ApiContext, SessionContext } from '../api/context'
import { alice, bob, carla, FakeApi } from '../test/fakeApi'
import { renderApp, renderRoute } from '../test/render'
import { ProjectPage } from './ProjectPage'

const dialog = () => screen.findByRole('dialog')

describe('ProjectPage as organizer', () => {
  it('waits for enough members before drawing', async () => {
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party', [], 'Budget 20\nBring snacks')
    renderApp(api, `/p/${id}`)
    expect(await screen.findByText('Waiting for members')).toBeInTheDocument()
    expect(screen.getByText('Invite at least 2 more people to draw names.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /draw names/i })).toBeDisabled()
    expect(screen.getByText('Organized by you')).toBeInTheDocument()
    expect(screen.getByText('(you)')).toBeInTheDocument()

  })

  it('says one more person when two members are in', async () => {
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party', [bob])
    renderApp(api, `/p/${id}`)
    expect(await screen.findByText('Invite at least 1 more person to draw names.')).toBeInTheDocument()
  })

  it('draws names after confirmation and reveals the match', async () => {
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party', [bob, carla])
    renderApp(api, `/p/${id}`)
    expect(await screen.findByText('Ready to draw')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: /draw names/i }))
    const d = await dialog()
    await userEvent.click(within(d).getByRole('button', { name: 'Cancel' }))
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())

    await userEvent.click(screen.getByRole('button', { name: /draw names/i }))
    await userEvent.click(within(await dialog()).getByRole('button', { name: 'Draw names' }))

    expect(await screen.findByText('Names have been drawn!')).toBeInTheDocument()
    expect(screen.getByText('Names drawn! Everyone can now see their match.')).toBeInTheDocument()
    expect(screen.queryByLabelText('Invite link')).not.toBeInTheDocument()
    expect(screen.queryByLabelText(/remove/i)).not.toBeInTheDocument()

    await userEvent.click(screen.getByRole('button', { name: /unwrap my match/i }))
    expect(screen.getByTestId('giftee-name')).toHaveTextContent('Bob C.')
    expect(screen.getByTestId('confetti')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: /hide/i }))
    expect(screen.queryByTestId('giftee-name')).not.toBeInTheDocument()
  })

  it('removes a member after confirmation', async () => {
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party', [bob, carla])
    renderApp(api, `/p/${id}`)
    expect(screen.queryByRole('button', { name: 'Remove Alice M.' })).not.toBeInTheDocument()

    // Cancelling keeps them.
    await userEvent.click(await screen.findByRole('button', { name: 'Remove Bob C.' }))
    let d = await screen.findByRole('dialog', { name: 'Remove Bob C.?' })
    expect(within(d).getByText(/won't be part of the draw/)).toBeInTheDocument()
    await userEvent.click(within(d).getByRole('button', { name: 'Cancel' }))
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
    expect(api.projects.get(id)!.members).toHaveLength(3)

    await userEvent.click(screen.getByRole('button', { name: 'Remove Bob C.' }))
    d = await screen.findByRole('dialog', { name: 'Remove Bob C.?' })
    await userEvent.click(within(d).getByRole('button', { name: 'Remove' }))
    expect(await screen.findByText('Bob C. was removed from the group.')).toBeInTheDocument()
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
    expect(screen.queryByRole('button', { name: 'Remove Bob C.' })).not.toBeInTheDocument()
    expect(api.projects.get(id)!.members.map((m) => m.id)).toEqual(['a', 'c'])
    // Down to 2 members: the draw waits for one more person.
    expect(screen.getByText('Invite at least 1 more person to draw names.')).toBeInTheDocument()
  })

  it('shows an error and keeps the member when removal fails', async () => {
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party', [bob, carla])
    renderApp(api, `/p/${id}`)
    await userEvent.click(await screen.findByRole('button', { name: 'Remove Carla G.' }))
    api.failNext = new ApiError(403, 'only the organizer can do that', 'forbidden')
    await userEvent.click(within(await screen.findByRole('dialog')).getByRole('button', { name: 'Remove' }))
    expect(await screen.findByText('Only the organizer can do that.')).toBeInTheDocument()
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
    expect(screen.getByRole('button', { name: 'Remove Carla G.' })).toBeInTheDocument()
    expect(api.projects.get(id)!.members).toHaveLength(3)
  })

  it('cannot remove members after the draw', async () => {
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party', [bob, carla])
    await api.draw(id)
    renderApp(api, `/p/${id}`)
    await screen.findByText('Names have been drawn!')
    expect(screen.queryByRole('button', { name: /^remove/i })).not.toBeInTheDocument()
  })

  it('deletes the group from the group menu', async () => {
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party')
    renderApp(api, `/p/${id}`)
    await userEvent.click(await screen.findByRole('button', { name: 'Group options' }))
    await userEvent.click(await screen.findByRole('menuitem', { name: /delete group/i }))
    await userEvent.click(within(await dialog()).getByRole('button', { name: 'Delete' }))
    expect(await screen.findByText('Your Secret Santas')).toBeInTheDocument()
    expect(api.projects.size).toBe(0)
  })

  it('deletes a drawn group from the organizer section after confirming', async () => {
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party', [bob, carla])
    await api.draw(id)
    renderApp(api, `/p/${id}`)
    await screen.findByText('Names have been drawn!')
    await userEvent.click(screen.getByRole('button', { name: /delete group/i }))
    const d = await screen.findByRole('dialog', { name: 'Delete group?' })
    expect(within(d).getByText(/"Party" and everyone's matches will be permanently deleted for all 3 members/)).toBeInTheDocument()
    await userEvent.click(within(d).getByRole('button', { name: 'Cancel' }))
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
    expect(api.projects.size).toBe(1)

    await userEvent.click(screen.getByRole('button', { name: /delete group/i }))
    await userEvent.click(within(await screen.findByRole('dialog')).getByRole('button', { name: 'Delete' }))
    expect(await screen.findByText('Your Secret Santas')).toBeInTheDocument()
    expect(api.projects.size).toBe(0)
  })

  it('keeps the group when deletion fails', async () => {
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party')
    renderApp(api, `/p/${id}`)
    await userEvent.click(await screen.findByRole('button', { name: /delete group/i }))
    api.failNext = new Error('only the organizer can do that')
    await userEvent.click(within(await dialog()).getByRole('button', { name: 'Delete' }))
    expect(await screen.findByText('only the organizer can do that')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Party' })).toBeInTheDocument()
    expect(api.projects.size).toBe(1)
  })

  it('shows members that the group was deleted', async () => {
    const api = new FakeApi(bob)
    const id = api.seed(alice, 'Party', [bob])
    renderRoute(
      <ApiContext.Provider value={api}>
        <SessionContext.Provider value={{ user: bob, signOut: () => {} }}>
          <ProjectPage pollMs={20} />
        </SessionContext.Provider>
      </ApiContext.Provider>,
      `/p/${id}`,
      '/p/:id',
    )
    await screen.findByText(/Waiting for Alice/)
    expect(screen.queryByRole('button', { name: /delete group/i })).not.toBeInTheDocument()
    api.projects.delete(id)
    expect(await screen.findByText("This group doesn't exist or has been deleted.")).toBeInTheDocument()
  })
})

describe('ProjectPage as guest or member', () => {
  it('lets an invited user join', async () => {
    const api = new FakeApi(bob)
    const id = api.seed(alice, 'Party')
    renderApp(api, `/p/${id}`)
    expect(await screen.findByText('Alice M. invited you')).toBeInTheDocument()
    expect(screen.queryByLabelText('Invite link')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Group options' })).not.toBeInTheDocument()
    expect(screen.getByText('Organized by Alice M.')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Join group' }))
    expect(await screen.findByText('Waiting for Alice to draw names. Come back here to see who you gift.')).toBeInTheDocument()
    expect(screen.getByText("You're in! 🎉")).toBeInTheDocument()
    expect(screen.getByLabelText('Invite link')).toBeInTheDocument()
    expect(screen.queryByLabelText(/remove/i)).not.toBeInTheDocument()
  })

  it('lets a member leave', async () => {
    const api = new FakeApi(bob)
    const id = api.seed(alice, 'Party', [bob])
    renderApp(api, `/p/${id}`)
    await userEvent.click(await screen.findByRole('button', { name: 'Group options' }))
    await userEvent.click(await screen.findByRole('menuitem', { name: /leave group/i }))
    await userEvent.click(within(await dialog()).getByRole('button', { name: 'Leave' }))
    expect(await screen.findByText('Alice M. invited you')).toBeInTheDocument()
  })

  it('tells outsiders that names were drawn', async () => {
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party', [bob, carla])
    await api.draw(id)
    api.user = { id: 'z', name: 'Zed', email: 'z@x' }
    renderApp(api, `/p/${id}`)
    expect(await screen.findByText('Names already drawn')).toBeInTheDocument()
  })

  it('shows a picture avatar for members who have one', async () => {
    const api = new FakeApi(carla)
    const id = api.seed(carla, 'Party')
    renderApp(api, `/p/${id}`)
    await screen.findByText('Party')
    expect(screen.getAllByRole('img', { name: 'Carla G.' })[0]).toHaveAttribute('src', 'https://img/c.png')
  })

  it('shows not found for missing groups', async () => {
    renderApp(new FakeApi(alice), '/p/missing')
    expect(await screen.findByText("This group doesn't exist or has been deleted.")).toBeInTheDocument()
  })

  it('keeps loading on transient errors', async () => {
    const api = new FakeApi(alice)
    const get = vi.spyOn(api, 'getProject').mockRejectedValue(new Error('network'))
    renderApp(api, '/p/x')
    await waitFor(() => expect(get).toHaveBeenCalled())
    expect(screen.getByTestId('loading')).toBeInTheDocument()
  })
})

function renderPage(api: FakeApi, id: string, pollMs: number) {
  return renderRoute(
    <ApiContext.Provider value={api}>
      <SessionContext.Provider value={{ user: api.user!, signOut: () => {} }}>
        <ProjectPage pollMs={pollMs} />
      </SessionContext.Provider>
    </ApiContext.Provider>,
    `/p/${id}`,
    '/p/:id',
  )
}

describe('ProjectPage live updates and sharing', () => {
  afterEach(() => {
    vi.restoreAllMocks()
    // @ts-expect-error cleanup of test-only stub
    delete navigator.share
  })



  it('polls for new members', async () => {
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party')
    renderPage(api, id, 20)
    await screen.findByText('Waiting for members')
    api.projects.get(id)!.members.push({ id: 'b', name: 'Bob C.' }, { id: 'c', name: 'Carla G.' })
    expect(await screen.findByText('Ready to draw')).toBeInTheDocument()
  })

  it('shares with the native share sheet when available', async () => {
    const share = vi.fn<Navigator['share']>().mockResolvedValue(undefined)
    Object.defineProperty(navigator, 'share', { value: share, configurable: true })
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party')
    renderPage(api, id, 60000)
    await userEvent.click(await screen.findByRole('button', { name: 'Share' }))
    expect(share).toHaveBeenCalledWith({ title: 'Join "Party" on Secret Santa', url: `${window.location.origin}/p/${id}` })
  })

  it('ignores a cancelled share sheet', async () => {
    const share = vi.fn<Navigator['share']>().mockRejectedValue(new Error('AbortError'))
    Object.defineProperty(navigator, 'share', { value: share, configurable: true })
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party')
    renderPage(api, id, 60000)
    await userEvent.click(await screen.findByRole('button', { name: 'Share' }))
    expect(share).toHaveBeenCalled()
  })

  it('copies the invite link', async () => {
    const user = userEvent.setup()
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party')
    renderPage(api, id, 60000)
    const input = await screen.findByLabelText('Invite link')
    await user.click(input)
    await user.click(screen.getByRole('button', { name: 'Copy link' }))
    expect(await screen.findByRole('button', { name: 'Copied' })).toBeInTheDocument()
    await expect(navigator.clipboard.readText()).resolves.toBe(`${window.location.origin}/p/${id}`)
  })
})

describe('Member names', () => {
  it('shows only first names and initials of members, but your own full name in the header', async () => {
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party', [bob, carla])
    renderApp(api, `/p/${id}`)
    const members = within((await screen.findByText('Members')).closest('.mantine-Card-root') as HTMLElement)
    expect(members.getByText('Bob C.')).toBeInTheDocument()
    expect(members.getByText('Carla G.')).toBeInTheDocument()
    expect(members.getByText(/Alice M\./)).toBeInTheDocument()
    expect(screen.queryByText('Bob Chen')).not.toBeInTheDocument()
    expect(screen.queryByText(/Gómez/)).not.toBeInTheDocument()
    expect(within(screen.getByRole('banner')).getByText('Alice Martin')).toBeInTheDocument()
  })
})

describe('Removed member', () => {
  it('sees the invitation again on their open page', async () => {
    const api = new FakeApi(bob)
    const id = api.seed(alice, 'Party', [bob, carla])
    renderRoute(
      <ApiContext.Provider value={api}>
        <SessionContext.Provider value={{ user: bob, signOut: () => {} }}>
          <ProjectPage pollMs={20} />
        </SessionContext.Provider>
      </ApiContext.Provider>,
      `/p/${id}`,
      '/p/:id',
    )
    await screen.findByText(/Waiting for Alice/)
    api.projects.get(id)!.members = api.projects.get(id)!.members.filter((m) => m.id !== 'b')
    expect(await screen.findByText('Alice M. invited you')).toBeInTheDocument()
  })
})

async function drawnGroupAsOwner() {
  const api = new FakeApi(alice)
  const id = api.seed(alice, 'Party', [bob, carla])
  await api.draw(id) // alice -> bob
  renderApp(api, `/p/${id}`)
  await screen.findByText('Names have been drawn!')
  return { api, id }
}

describe('Redraw', () => {


  it('asks for confirmation and gives the organizer a new match', async () => {
    const { api, id } = await drawnGroupAsOwner()
    expect(screen.getByText(/Drawn Dec 20/)).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: /unwrap my match/i }))
    expect(screen.getByTestId('giftee-name')).toHaveTextContent('Bob C.')

    // Cancelling keeps everything as it was.
    await userEvent.click(screen.getByRole('button', { name: /redraw names/i }))
    let d = await screen.findByRole('dialog', { name: 'Redraw names?' })
    expect(within(d).getByText(/Everyone will get a new match/)).toBeInTheDocument()
    await userEvent.click(within(d).getByRole('button', { name: 'Cancel' }))
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
    expect(api.draws).toBe(1)
    expect(screen.getByTestId('giftee-name')).toHaveTextContent('Bob C.')

    // Confirming redraws, hides the old reveal and shows the new match.
    await userEvent.click(screen.getByRole('button', { name: /redraw names/i }))
    d = await screen.findByRole('dialog', { name: 'Redraw names?' })
    await userEvent.click(within(d).getByRole('button', { name: 'Redraw' }))
    expect(await screen.findByText('Names redrawn! Everyone has a new match.')).toBeInTheDocument()
    expect(api.draws).toBe(2)
    expect(screen.queryByTestId('giftee-name')).not.toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: /unwrap my match/i }))
    expect(screen.getByTestId('giftee-name')).toHaveTextContent('Carla G.')
    expect(api.projects.get(id)!.assignments).toEqual({ a: 'c', b: 'a', c: 'b' })
  })

  it('is also available from the group menu', async () => {
    const { api } = await drawnGroupAsOwner()
    await userEvent.click(screen.getByRole('button', { name: 'Group options' }))
    await userEvent.click(await screen.findByRole('menuitem', { name: /redraw names/i }))
    const d = await screen.findByRole('dialog', { name: 'Redraw names?' })
    await userEvent.click(within(d).getByRole('button', { name: 'Redraw' }))
    await waitFor(() => expect(api.draws).toBe(2))
  })

  it('keeps the current match when the redraw fails', async () => {
    const { api } = await drawnGroupAsOwner()
    api.failNext = new Error('only the organizer can do that')
    await userEvent.click(screen.getByRole('button', { name: /redraw names/i }))
    await userEvent.click(within(await screen.findByRole('dialog')).getByRole('button', { name: 'Redraw' }))
    expect(await screen.findByText('only the organizer can do that')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: /unwrap my match/i }))
    expect(screen.getByTestId('giftee-name')).toHaveTextContent('Bob C.')
  })

  it('is not offered before the draw or to other members', async () => {
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party', [bob, carla])
    const { unmount } = renderApp(api, `/p/${id}`)
    await screen.findByText('Ready to draw')
    await userEvent.click(screen.getByRole('button', { name: 'Group options' }))
    await screen.findByRole('menuitem', { name: /delete group/i })
    expect(screen.queryByRole('menuitem', { name: /redraw/i })).not.toBeInTheDocument()
    unmount()

    await api.draw(id)
    api.user = bob
    renderApp(api, `/p/${id}`)
    await screen.findByText('Names have been drawn!')
    expect(screen.queryByRole('button', { name: /redraw/i })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Group options' })).not.toBeInTheDocument()
  })

  it('tells members with the page open that they have a new match', async () => {
    const api = new FakeApi(alice)
    const id = api.seed(alice, 'Party', [bob, carla])
    await api.draw(id) // bob -> carla
    api.user = bob
    renderRoute(
      <ApiContext.Provider value={api}>
        <SessionContext.Provider value={{ user: bob, signOut: () => {} }}>
          <ProjectPage pollMs={20} />
        </SessionContext.Provider>
      </ApiContext.Provider>,
      `/p/${id}`,
      '/p/:id',
    )
    await userEvent.click(await screen.findByRole('button', { name: /unwrap my match/i }))
    expect(screen.getByTestId('giftee-name')).toHaveTextContent('Carla G.')

    api.user = alice
    await api.redraw(id) // bob -> alice
    api.user = bob
    expect(await screen.findByText('Names were redrawn')).toBeInTheDocument()
    expect(screen.queryByTestId('giftee-name')).not.toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: /unwrap my match/i }))
    expect(screen.getByTestId('giftee-name')).toHaveTextContent('Alice M.')
  })
})

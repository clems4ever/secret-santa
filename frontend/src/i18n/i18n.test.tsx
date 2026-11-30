import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { ApiError } from '../api/client'
import { alice, bob, carla, FakeApi } from '../test/fakeApi'
import { renderApp } from '../test/render'
import { I18nProvider } from './I18nProvider'
import { initialLanguage, isLanguage } from './language'
import { useI18n } from './useI18n'
import { languages, messages } from './messages'

type Tree = { [k: string]: unknown }

function shape(obj: Tree, prefix = ''): string[] {
  return Object.entries(obj).flatMap(([k, v]) =>
    v && typeof v === 'object' ? shape(v as Tree, `${prefix}${k}.`) : [`${prefix}${k}:${typeof v}`],
  )
}

function strings(obj: Tree): string[] {
  return Object.values(obj).flatMap((v) =>
    typeof v === 'string' ? [v] : typeof v === 'function' ? [String(v(2, 2))] : v && typeof v === 'object' ? strings(v as Tree) : [],
  )
}

describe('messages', () => {
  it('every language has exactly the same keys and kinds as English', () => {
    const reference = shape(messages.en).toSorted()
    for (const l of languages) expect(shape(messages[l]).toSorted()).toEqual(reference)
  })

  it('French is actually translated', () => {
    const en = strings(messages.en)
    const fr = strings(messages.fr)
    const same = fr.filter((s, i) => s === en[i] && !['Description'].includes(s))
    expect(same).toEqual([])
  })

  it('French uses French punctuation spacing', () => {
    for (const s of strings(messages.fr)) {
      expect(s).not.toMatch(/\S[!?]/u)
      expect(s).not.toMatch(/ [!?]/)
    }
  })

  it('handles plurals', () => {
    expect(messages.en.dashboard.members(1)).toBe('1 member')
    expect(messages.en.dashboard.members(3)).toBe('3 members')
    expect(messages.fr.dashboard.members(1)).toBe('1 membre')
    expect(messages.fr.dashboard.members(3)).toBe('3 membres')
    expect(messages.fr.project.inviteMore(1)).toContain('1 personne pour')
    expect(messages.fr.project.inviteMore(2)).toContain('2 personnes pour')
  })
})

const storage = (v: string | null) => ({ getItem: () => v })

describe('initialLanguage', () => {
  it('prefers the saved choice, then the server default, then English', () => {
    expect(initialLanguage('en', storage('fr'))).toBe('fr')
    expect(initialLanguage('fr', storage(null))).toBe('fr')
    expect(initialLanguage('de', storage('xx'))).toBe('en')
    expect(initialLanguage(undefined, storage(null))).toBe('en')
    expect(initialLanguage(undefined)).toBe('en')
  })
  it('validates languages', () => {
    expect(isLanguage('fr')).toBe(true)
    expect(isLanguage('FR')).toBe(false)
    expect(isLanguage(3)).toBe(false)
  })
})

function Probe({ error }: { error: unknown }) {
  const { errorMessage, formatDate } = useI18n()
  return (
    <>
      <span data-testid="msg">{errorMessage(error)}</span>
      <span data-testid="date">{formatDate('2026-12-20T09:30:00Z')}</span>
    </>
  )
}

describe('I18nProvider', () => {
  it('translates API errors by code and falls back to the message', () => {
    const cases: [unknown, string][] = [
      [new ApiError(403, 'only the organizer can do that', 'forbidden'), "Seul l'organisateur peut faire cela."],
      [new ApiError(418, 'teapot', 'unknown_code'), 'teapot'],
      [new Error('network down'), 'network down'],
      ['weird', 'Une erreur est survenue'],
    ]
    for (const [error, expected] of cases) {
      const { unmount } = render(
        <I18nProvider initial="fr">
          <Probe error={error} />
        </I18nProvider>,
      )
      expect(screen.getByTestId('msg').textContent).toBe(expected)
      expect(screen.getByTestId('date').textContent).toMatch(/20 déc/)
      unmount()
    }
  })

  it('requires the provider', () => {
    expect(() => render(<Probe error={null} />)).toThrow('I18nProvider missing')
  })
})

describe('language in the app', () => {
  it('uses the server default language', async () => {
    const api = new FakeApi(null)
    api.defaultLanguage = 'fr'
    renderApp(api)
    expect(await screen.findByText('Les échanges de cadeaux, version féerique')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /continuer avec google/i })).toBeInTheDocument()
    await waitFor(() => expect(document.documentElement.lang).toBe('fr'))
  })

  it('falls back to English when the config cannot be loaded', async () => {
    const api = new FakeApi(null)
    api.config = () => Promise.reject(new Error('offline'))
    renderApp(api)
    expect(await screen.findByText('Gift exchanges, made merry')).toBeInTheDocument()
  })

  it('lets visitors switch language and remembers it', async () => {
    const api = new FakeApi(null)
    api.defaultLanguage = 'fr'
    const { unmount } = renderApp(api)
    await screen.findByText('Les échanges de cadeaux, version féerique')
    expect(screen.queryByRole('button', { name: /français/i })).not.toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: /english/i }))
    expect(await screen.findByText('Gift exchanges, made merry')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /français/i })).toBeInTheDocument()
    expect(localStorage.getItem('santa.language')).toBe('en')
    await waitFor(() => expect(document.documentElement.lang).toBe('en'))
    unmount()

    // The saved choice wins over the server default on the next visit.
    renderApp(api)
    expect(await screen.findByText('Gift exchanges, made merry')).toBeInTheDocument()
  })

  it('shows the whole signed-in experience in French', async () => {
    const api = new FakeApi(alice)
    api.defaultLanguage = 'fr'
    const id = api.seed(alice, 'Fête', [bob, carla], 'Budget 20 €')
    renderApp(api)
    expect(await screen.findByText('Vos Secret Santa')).toBeInTheDocument()
    expect(screen.getByText('Bonjour Alice')).toBeInTheDocument()
    expect(await screen.findByText('3 membres')).toBeInTheDocument()
    expect(screen.getByText('Ouvert')).toBeInTheDocument()

    await userEvent.click(screen.getByText('Fête'))
    expect(await screen.findByText('Prêt pour le tirage')).toBeInTheDocument()
    expect(screen.getByText('Organisé par vous')).toBeInTheDocument()
    expect(screen.getByLabelText("Lien d'invitation")).toBeInTheDocument()
    expect(screen.getByText('Organisateur')).toBeInTheDocument()

    await userEvent.click(screen.getByRole('button', { name: 'Tirer au sort' }))
    const d = await screen.findByRole('dialog', { name: messages.fr.project.confirmDrawTitle })
    await userEvent.click(within(d).getByRole('button', { name: 'Tirer au sort' }))
    expect(await screen.findByText('Le tirage a eu lieu !')).toBeInTheDocument()
    expect(screen.getByText(/Tirage du 20 déc/)).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Découvrir à qui j’offre' }))
    expect(screen.getByTestId('giftee-name')).toHaveTextContent('Bob C.')

    // Server errors are translated from their code.
    api.failNext = new ApiError(403, 'only the organizer can do that', 'forbidden')
    await userEvent.click(screen.getByRole('button', { name: 'Refaire le tirage' }))
    await userEvent.click(within(await screen.findByRole('dialog')).getByRole('button', { name: 'Refaire' }))
    expect(await screen.findByText("Seul l'organisateur peut faire cela.")).toBeInTheDocument()
    expect(api.projects.get(id)!.drawnAt).not.toBeNull()

    // Switching language from the account menu updates everything in place.
    await userEvent.click(screen.getByRole('button', { name: 'Menu du compte' }))
    expect(await screen.findByRole('menuitem', { name: /français/i })).toHaveAttribute('aria-current', 'true')
    await userEvent.click(screen.getByRole('menuitem', { name: /english/i }))
    expect(await screen.findByText('Your Secret Santa match')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /hide/i })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /redraw names/i })).toBeInTheDocument()
    expect(localStorage.getItem('santa.language')).toBe('en')
    await userEvent.click(screen.getByRole('button', { name: 'Account menu' }))
    expect(await screen.findByRole('menuitem', { name: /english/i })).toHaveAttribute('aria-current', 'true')
    expect(screen.getByRole('menuitem', { name: /français/i })).not.toHaveAttribute('aria-current')
  })
})

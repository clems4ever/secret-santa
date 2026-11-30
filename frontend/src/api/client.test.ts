import { describe, expect, it, vi } from 'vitest'
import { ApiError, HttpApi } from './client'

type FetchFn = (input: string, init?: RequestInit) => Promise<Response>

function respond(status: number, body?: unknown) {
  return new Response(body === undefined ? null : typeof body === 'string' ? body : JSON.stringify(body), { status })
}

describe('HttpApi', () => {
  it('sends JSON requests and parses responses', async () => {
    const fetchFn = vi.fn<FetchFn>().mockResolvedValue(respond(201, { id: 'x' }))
    const api = new HttpApi(fetchFn)
    await expect(api.createProject({ title: 't', description: 'd', eventDate: null })).resolves.toEqual({ id: 'x' })
    expect(fetchFn).toHaveBeenCalledWith('/api/projects', {
      method: 'POST',
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json' },
      body: '{"title":"t","description":"d","eventDate":""}',
    })
  })

  it.each([
    ['listProjects', [], 'GET', '/api/projects'],
    ['getProject', ['a/b'], 'GET', '/api/projects/a%2Fb'],
    ['join', ['p'], 'POST', '/api/projects/p/join'],
    ['leave', ['p'], 'POST', '/api/projects/p/leave'],
    ['draw', ['p'], 'POST', '/api/projects/p/draw'],
    ['redraw', ['p'], 'POST', '/api/projects/p/redraw'],
    ['matches', ['p'], 'GET', '/api/projects/p/matches'],
    ['removeMember', ['p', 'm'], 'DELETE', '/api/projects/p/members/m'],
    ['deleteProject', ['p'], 'DELETE', '/api/projects/p'],
    ['logout', [], 'POST', '/auth/logout'],
  ] as const)('%s calls %s %s', async (method, args, verb, path) => {
    const fetchFn = vi.fn<FetchFn>().mockResolvedValue(respond(204))
    const api = new HttpApi(fetchFn)
    await (api[method] as (...a: string[]) => Promise<unknown>)(...args)
    expect(fetchFn).toHaveBeenCalledWith(path, expect.objectContaining({ method: verb, body: undefined }))
  })

  it('builds the login URL', () => {
    expect(new HttpApi(vi.fn<FetchFn>()).loginUrl('/p/x?y=1')).toBe('/auth/login?next=%2Fp%2Fx%3Fy%3D1')
  })

  it('returns null from me() when signed out', async () => {
    const api = new HttpApi(vi.fn<FetchFn>().mockResolvedValue(respond(200, null)))
    await expect(api.me()).resolves.toBeNull()
  })

  it('returns the user from me()', async () => {
    const api = new HttpApi(vi.fn<FetchFn>().mockResolvedValue(respond(200, { id: 'a' })))
    await expect(api.me()).resolves.toEqual({ id: 'a' })
  })

  it('rethrows other errors from me()', async () => {
    const api = new HttpApi(vi.fn<FetchFn>().mockResolvedValue(respond(500, 'oops')))
    await expect(api.me()).rejects.toMatchObject({ status: 500, message: 'Something went wrong' })
  })

  it('surfaces server error messages', async () => {
    const api = new HttpApi(vi.fn<FetchFn>().mockResolvedValue(respond(409, { error: 'names have already been drawn' })))
    const err = await api.draw('p').catch((e) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect(err).toMatchObject({ status: 409, message: 'names have already been drawn' })
  })
})

describe('HttpApi config and error codes', () => {
  it('loads the public config', async () => {
    const fetchFn = vi.fn<FetchFn>().mockResolvedValue(respond(200, { defaultLanguage: 'fr' }))
    await expect(new HttpApi(fetchFn).config()).resolves.toEqual({ defaultLanguage: 'fr' })
    expect(fetchFn).toHaveBeenCalledWith('/api/config', expect.objectContaining({ method: 'GET' }))
  })

  it('keeps the error code', async () => {
    const api = new HttpApi(vi.fn<FetchFn>().mockResolvedValue(respond(403, { error: 'nope', code: 'forbidden' })))
    await expect(api.draw('p')).rejects.toMatchObject({ status: 403, code: 'forbidden', message: 'nope' })
  })
})

it('updates project details with PATCH', async () => {
  const fetchFn = vi.fn<FetchFn>().mockResolvedValue(respond(200, { id: 'p' }))
  await new HttpApi(fetchFn).updateProject('p', { title: 'T', description: '', eventDate: '2026-12-19' })
  expect(fetchFn).toHaveBeenCalledWith('/api/projects/p', expect.objectContaining({
    method: 'PATCH',
    body: '{"title":"T","description":"","eventDate":"2026-12-19"}',
  }))
})

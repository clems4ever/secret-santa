import type { Match, Project, ProjectDetails, User } from './types'

export class ApiError extends Error {
  readonly status: number
  /** Stable error code from the server, used for translations. */
  readonly code?: string
  constructor(status: number, message: string, code?: string) {
    super(message)
    this.status = status
    this.code = code
  }
}

export interface PublicConfig {
  defaultLanguage: string
}

/** Everything the UI needs from the backend. Tests inject a double. */
export interface Api {
  config(): Promise<PublicConfig>
  me(): Promise<User | null>
  logout(): Promise<void>
  loginUrl(next: string): string
  listProjects(): Promise<Project[]>
  createProject(details: ProjectDetails): Promise<Project>
  updateProject(id: string, details: ProjectDetails): Promise<Project>
  getProject(id: string): Promise<Project>
  join(id: string): Promise<Project>
  leave(id: string): Promise<Project>
  draw(id: string): Promise<Project>
  redraw(id: string): Promise<Project>
  /** The whole draw; organizer only. */
  matches(id: string): Promise<Match[]>
  removeMember(id: string, memberId: string): Promise<Project>
  deleteProject(id: string): Promise<void>
}

const toBody = (d: ProjectDetails) => ({ title: d.title, description: d.description, eventDate: d.eventDate ?? '' })

type Fetch = (input: string, init?: RequestInit) => Promise<Response>

export class HttpApi implements Api {
  private readonly fetchFn: Fetch

  constructor(fetchFn: Fetch) {
    this.fetchFn = fetchFn
  }

  private async request<T>(method: string, path: string, body?: unknown): Promise<T> {
    const res = await this.fetchFn(path, {
      method,
      credentials: 'same-origin',
      headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    })
    if (res.status === 204) return undefined as T
    const data = await res.json().catch(() => ({}))
    if (!res.ok) throw new ApiError(res.status, data.error ?? 'Something went wrong', data.code)
    return data as T
  }

  /** The signed-in user, or null when signed out (answered with 200). */
  me = () => this.request<User | null>('GET', '/api/me')

  config = () => this.request<PublicConfig>('GET', '/api/config')
  logout = () => this.request<void>('POST', '/auth/logout')
  loginUrl = (next: string) => `/auth/login?next=${encodeURIComponent(next)}`
  listProjects = () => this.request<Project[]>('GET', '/api/projects')
  createProject = (details: ProjectDetails) => this.request<Project>('POST', '/api/projects', toBody(details))
  updateProject = (id: string, details: ProjectDetails) =>
    this.request<Project>('PATCH', `/api/projects/${encodeURIComponent(id)}`, toBody(details))
  getProject = (id: string) => this.request<Project>('GET', `/api/projects/${encodeURIComponent(id)}`)
  join = (id: string) => this.request<Project>('POST', `/api/projects/${encodeURIComponent(id)}/join`)
  leave = (id: string) => this.request<Project>('POST', `/api/projects/${encodeURIComponent(id)}/leave`)
  draw = (id: string) => this.request<Project>('POST', `/api/projects/${encodeURIComponent(id)}/draw`)
  redraw = (id: string) => this.request<Project>('POST', `/api/projects/${encodeURIComponent(id)}/redraw`)
  matches = (id: string) => this.request<Match[]>('GET', `/api/projects/${encodeURIComponent(id)}/matches`)
  removeMember = (id: string, memberId: string) =>
    this.request<Project>('DELETE', `/api/projects/${encodeURIComponent(id)}/members/${encodeURIComponent(memberId)}`)
  deleteProject = (id: string) => this.request<void>('DELETE', `/api/projects/${encodeURIComponent(id)}`)
}

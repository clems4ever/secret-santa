import { ApiError, type Api } from '../api/client'
import { MIN_MEMBERS_TO_DRAW, type Match, type ProjectDetails, type Person, type Project, type User } from '../api/types'

interface Stored {
  id: string
  title: string
  description: string
  eventDate: string | null
  ownerId: string
  members: Person[]
  assignments: Record<string, string> | null
  createdAt: string
  drawnAt: string | null
}

export const alice: User = { id: 'a', name: 'Alice Martin', email: 'alice@example.com' }
export const bob: User = { id: 'b', name: 'Bob Chen', email: 'bob@example.com' }
export const carla: User = { id: 'c', name: 'Carla Gómez', email: 'carla@example.com', picture: 'https://img/c.png' }

/** Like the backend: others only see a first name and last-name initial. */
function publicName(full: string): string {
  const [first = '', ...rest] = full.trim().split(/\s+/)
  const initial = rest.at(-1)?.charAt(0).toUpperCase()
  return initial ? `${first} ${initial}.` : first
}

const asPublic = (p: Person): Person => ({ ...p, name: publicName(p.name) })

/** In-memory double of the backend, following the same rules. */
export class FakeApi implements Api {
  user: User | null
  defaultLanguage = 'en'
  projects = new Map<string, Stored>()
  failNext: Error | null = null
  private seq = 0

  constructor(user: User | null = alice) {
    this.user = user
  }

  private async guard<T>(fn: (u: User) => T): Promise<T> {
    if (this.failNext) {
      const e = this.failNext
      this.failNext = null
      throw e
    }
    if (!this.user) throw new ApiError(401, 'please sign in')
    return fn(this.user)
  }

  private find(id: string): Stored {
    const p = this.projects.get(id)
    if (!p) throw new ApiError(404, 'project not found')
    return p
  }

  view(p: Stored, viewer: string): Project {
    const owner = p.members.find((m) => m.id === p.ownerId)!
    const gifteeId = p.assignments?.[viewer]
    return {
      id: p.id,
      title: p.title,
      description: p.description,
      eventDate: p.eventDate,
      createdAt: p.createdAt,
      drawnAt: p.drawnAt,
      owner: asPublic(owner),
      members: p.members.map(asPublic),
      isOwner: p.ownerId === viewer,
      isMember: p.members.some((m) => m.id === viewer),
      giftee: ((g) => (g ? asPublic(g) : null))(p.members.find((m) => m.id === gifteeId)),
    }
  }

  seed(owner: User, title: string, others: User[] = [], description = '', eventDate: string | null = null): string {
    const id = `p${++this.seq}`
    this.projects.set(id, {
      id,
      title,
      description,
      eventDate,
      ownerId: owner.id,
      members: [owner, ...others].map((u) => ({ id: u.id, name: u.name, picture: u.picture })),
      assignments: null,
      createdAt: new Date(2026, 11, this.seq).toISOString(),
      drawnAt: null,
    })
    return id
  }

  async config() {
    return { defaultLanguage: this.defaultLanguage }
  }
  async me() {
    if (this.failNext) return this.guard(() => null)
    return this.user
  }
  async logout() {
    this.user = null
  }
  loginUrl(next: string) {
    return `/auth/login?next=${encodeURIComponent(next)}`
  }
  listProjects() {
    return this.guard((u) =>
      [...this.projects.values()].filter((p) => p.members.some((m) => m.id === u.id)).map((p) => this.view(p, u.id)),
    )
  }
  createProject(d: ProjectDetails) {
    return this.guard((u) => this.view(this.find(this.seed(u, d.title, [], d.description, d.eventDate)), u.id))
  }
  updateProject(id: string, d: ProjectDetails) {
    return this.guard((u) => {
      const p = this.find(id)
      if (p.ownerId !== u.id) throw new ApiError(403, 'only the organizer can do that', 'forbidden')
      Object.assign(p, { title: d.title, description: d.description, eventDate: d.eventDate })
      return this.view(p, u.id)
    })
  }
  getProject(id: string) {
    return this.guard((u) => this.view(this.find(id), u.id))
  }
  join(id: string) {
    return this.guard((u) => {
      const p = this.find(id)
      if (p.drawnAt) throw new ApiError(409, 'names have already been drawn')
      if (!p.members.some((m) => m.id === u.id)) p.members.push({ id: u.id, name: u.name, picture: u.picture })
      return this.view(p, u.id)
    })
  }
  leave(id: string) {
    return this.guard((u) => {
      const p = this.find(id)
      p.members = p.members.filter((m) => m.id !== u.id)
      return this.view(p, u.id)
    })
  }
  draws = 0

  /** Deterministic draw: each member gifts the one `shift` places later. */
  private assign(p: Stored, shift: number) {
    const n = p.members.length
    p.assignments = {}
    p.members.forEach((m, i) => (p.assignments![m.id] = p.members[(i + shift) % n]!.id))
    p.drawnAt = new Date(Date.UTC(2026, 11, 20, 9, ++this.draws)).toISOString()
  }

  draw(id: string) {
    return this.guard((u) => {
      const p = this.find(id)
      if (p.members.length < MIN_MEMBERS_TO_DRAW) throw new ApiError(409, 'not enough members')
      this.assign(p, 1)
      return this.view(p, u.id)
    })
  }
  redraw(id: string) {
    return this.guard((u) => {
      const p = this.find(id)
      if (!p.drawnAt) throw new ApiError(409, 'names have not been drawn yet')
      this.assign(p, p.members.length - 1) // reverse direction: always different for 3+
      return this.view(p, u.id)
    })
  }
  matches(id: string) {
    return this.guard((u): Match[] => {
      const p = this.find(id)
      if (p.ownerId !== u.id) throw new ApiError(403, 'only the organizer can do that', 'forbidden')
      if (!p.assignments) throw new ApiError(409, 'names have not been drawn yet', 'not_drawn')
      const byId = new Map(p.members.map((m) => [m.id, m]))
      return p.members
        .map((m) => ({ giver: asPublic(m), receiver: asPublic(byId.get(p.assignments![m.id]!)!) }))
        .toSorted((a, b) => a.giver.name.localeCompare(b.giver.name))
    })
  }
  removeMember(id: string, memberId: string) {
    return this.guard((u) => {
      const p = this.find(id)
      p.members = p.members.filter((m) => m.id !== memberId)
      return this.view(p, u.id)
    })
  }
  deleteProject(id: string) {
    return this.guard(() => {
      this.find(id)
      this.projects.delete(id)
    })
  }
}

export interface User {
  id: string
  email: string
  name: string
  picture?: string
}

export interface Person {
  id: string
  name: string
  picture?: string
}

export interface Project {
  id: string
  title: string
  description: string
  createdAt: string
  drawnAt: string | null
  owner: Person
  members: Person[]
  isOwner: boolean
  isMember: boolean
  giftee: Person | null
}

export interface NewProject {
  title: string
  description: string
}

export const MIN_MEMBERS_TO_DRAW = 3

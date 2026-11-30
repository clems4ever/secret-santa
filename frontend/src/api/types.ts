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
  /** Day of the exchange, YYYY-MM-DD. */
  eventDate: string | null
  createdAt: string
  drawnAt: string | null
  owner: Person
  members: Person[]
  isOwner: boolean
  isMember: boolean
  giftee: Person | null
}

/** One line of the organizer's table: giver gives a gift to receiver. */
export interface Match {
  giver: Person
  receiver: Person
}

export interface ProjectDetails {
  title: string
  description: string
  /** YYYY-MM-DD, or null for no date. */
  eventDate: string | null
}

export const MIN_MEMBERS_TO_DRAW = 3

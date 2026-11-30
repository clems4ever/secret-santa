import { Avatar, type AvatarProps } from '@mantine/core'
import type { Person } from '../api/types'

export function PersonAvatar({ person, ...props }: { person: Person } & AvatarProps) {
  return (
    <Avatar src={person.picture || null} name={person.name} color="initials" alt={person.name} {...props} />
  )
}

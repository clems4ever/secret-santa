import { expect, it } from 'vitest'
import { firstName } from './names'

it('takes the first word of a name', () => {
  expect(firstName('Alice Martin')).toBe('Alice')
  expect(firstName('  Bob C. ')).toBe('Bob')
  expect(firstName('Cher')).toBe('Cher')
  expect(firstName('')).toBe('')
})

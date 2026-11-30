import { render, screen } from '@testing-library/react'
import { expect, it } from 'vitest'
import { Providers } from './Providers'

it('renders children inside the Mantine theme', () => {
  render(
    <Providers>
      <span>hello</span>
    </Providers>,
  )
  expect(screen.getByText('hello')).toBeInTheDocument()
})

import { describe, expect, it } from 'vitest'
import { allowConsoleErrors, captureConsole, takeConsoleOutput } from './console'

describe('console capture', () => {
  it('records warnings and errors so the test fails', () => {
    captureConsole('warn')('careful', 42)
    captureConsole('error')(new Error('boom'))
    expect(takeConsoleOutput()).toEqual(['console.warn: careful 42', 'console.error: Error: boom'])
    expect(takeConsoleOutput()).toEqual([])
  })

  it('lets a test opt out when it expects an error', () => {
    captureConsole('error')('expected')
    allowConsoleErrors()
    expect(takeConsoleOutput()).toEqual([])
  })

  it('is active during tests', () => {
    // eslint-disable-next-line no-console -- exercising the global capture
    console.warn('captured')
    expect(takeConsoleOutput()).toEqual(['console.warn: captured'])
  })
})

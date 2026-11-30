import '@testing-library/jest-dom/vitest'
import { notifications } from '@mantine/notifications'
import { act, cleanup } from '@testing-library/react'
import { afterEach, beforeEach, vi } from 'vitest'
import { captureConsole, takeConsoleOutput } from './console'

beforeEach(() => {
  vi.spyOn(console, 'error').mockImplementation(captureConsole('error'))
  vi.spyOn(console, 'warn').mockImplementation(captureConsole('warn'))
})

afterEach(() => {
  cleanup()
  localStorage.clear()
  document.documentElement.lang = ''
  // The notifications store is global; start every test with an empty queue.
  act(() => notifications.clean())
  const output = takeConsoleOutput()
  if (output.length > 0) {
    throw new Error(`Unexpected console output (warnings are errors):\n${output.join('\n')}`)
  }
})

const { getComputedStyle } = window
window.getComputedStyle = (elt) => getComputedStyle(elt)
HTMLElement.prototype.scrollIntoView = () => {}

Object.defineProperty(window, 'matchMedia', {
  writable: true,
  value: (query: string) => ({
    matches: false,
    media: query,
    onchange: null,
    addListener: () => {},
    removeListener: () => {},
    addEventListener: () => {},
    removeEventListener: () => {},
    dispatchEvent: () => false,
  }),
})

class ResizeObserver {
  observe() {}
  unobserve() {}
  disconnect() {}
}
window.ResizeObserver = ResizeObserver

Object.defineProperty(document, 'fonts', {
  value: { addEventListener: () => {}, removeEventListener: () => {} },
})

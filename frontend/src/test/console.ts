// Collects console.error / console.warn output so tests fail on unexpected
// warnings (React act() warnings, failed prop types, …).
const logged: string[] = []
let allowed = false

export function captureConsole(kind: 'error' | 'warn') {
  return (...args: unknown[]) => {
    logged.push(`console.${kind}: ${args.map(String).join(' ')}`)
  }
}

/** For tests that deliberately trigger an error React will log. */
export function allowConsoleErrors() {
  allowed = true
}

/** Returns what was logged since the last call and resets. */
export function takeConsoleOutput(): string[] {
  const out = allowed ? [] : logged.slice()
  logged.length = 0
  allowed = false
  return out
}

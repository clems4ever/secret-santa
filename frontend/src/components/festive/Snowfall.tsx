import type { CSSProperties } from 'react'
import classes from './festive.module.css'

/** Deterministic pseudo-random in [0, 1) so renders are stable. */
export function rand(i: number, k: number): number {
  const x = Math.sin(i * 12.9898 + k * 78.233) * 43758.5453
  return x - Math.floor(x)
}

export function Snowfall({ count = 40, className }: { count?: number; className?: string }) {
  return (
    <div className={`${classes.snow} ${className ?? ''}`} aria-hidden="true" data-testid="snowfall">
      {Array.from({ length: count }, (_, i) => {
        const size = 2 + rand(i, 1) * 5
        const style = {
          left: `${rand(i, 2) * 100}%`,
          width: size,
          height: size,
          opacity: 0.35 + rand(i, 3) * 0.6,
          animationDuration: `${7 + rand(i, 4) * 9}s`,
          animationDelay: `-${rand(i, 5) * 16}s`,
          '--drift': `${(rand(i, 6) - 0.5) * 80}px`,
        } as CSSProperties
        return <span key={i} className={classes.flake} style={style} />
      })}
    </div>
  )
}

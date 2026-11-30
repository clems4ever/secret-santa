import type { CSSProperties } from 'react'
import classes from './festive.module.css'
import { rand } from './random'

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

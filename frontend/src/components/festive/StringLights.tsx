import type { CSSProperties } from 'react'
import classes from './festive.module.css'

const colors = ['#ff4d5e', '#ffd43b', '#40c057', '#4dabf7', '#ff922b']

export function StringLights({ count = 90 }: { count?: number }) {
  return (
    <div className={classes.lights} aria-hidden="true" data-testid="string-lights">
      {Array.from({ length: count }, (_, i) => (
        <span
          key={i}
          className={classes.bulb}
          style={{ '--bulb': colors[i % colors.length], animationDelay: `${(i % 7) * 0.37}s` } as CSSProperties}
        />
      ))}
    </div>
  )
}

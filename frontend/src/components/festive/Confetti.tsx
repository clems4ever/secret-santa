import type { CSSProperties } from 'react'
import { rand } from './Snowfall'
import classes from './festive.module.css'

const colors = ['#ffd43b', '#ffffff', '#69db7c', '#ffa8a8', '#f6d97b']

/** A one-shot burst of sparkles from the centre of its container. */
export function Confetti({ count = 28 }: { count?: number }) {
  return (
    <div className={classes.confetti} aria-hidden="true" data-testid="confetti">
      {Array.from({ length: count }, (_, i) => {
        const angle = (i / count) * Math.PI * 2 + rand(i, 1) * 0.4
        const dist = 90 + rand(i, 2) * 120
        const style = {
          background: colors[i % colors.length],
          '--x': `${Math.cos(angle) * dist}px`,
          '--y': `${Math.sin(angle) * dist}px`,
          '--r': `${rand(i, 3) * 540}deg`,
          animationDelay: `${rand(i, 4) * 0.15}s`,
          borderRadius: i % 3 === 0 ? '50%' : 2,
        } as CSSProperties
        return <span key={i} className={classes.piece} style={style} />
      })}
    </div>
  )
}

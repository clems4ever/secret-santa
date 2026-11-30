import type { CSSProperties } from 'react'
import classes from './festive.module.css'

interface Props {
  color: string
  size?: number
  drop?: number
  left: string
  delay?: number
}

/** A glossy bauble hanging on a thread, gently swinging. */
export function Ornament({ color, size = 34, drop = 40, left, delay = 0 }: Props) {
  const id = `orn-${color.replace('#', '')}-${size}`
  return (
    <svg
      className={classes.ornament}
      style={{ left, animationDelay: `${delay}s` } as CSSProperties}
      width={size}
      height={drop + size + 8}
      viewBox={`0 0 ${size} ${drop + size + 8}`}
      aria-hidden="true"
    >
      <defs>
        <radialGradient id={id} cx="35%" cy="30%" r="75%">
          <stop offset="0" stopColor="#fff" stopOpacity="0.85" />
          <stop offset="0.18" stopColor={color} />
          <stop offset="1" stopColor={color} stopOpacity="0.75" />
        </radialGradient>
      </defs>
      <line x1={size / 2} y1="0" x2={size / 2} y2={drop} stroke="rgba(255,255,255,0.55)" strokeWidth="1" />
      <rect x={size / 2 - 5} y={drop} width="10" height="7" rx="1.5" fill="#e9c46a" />
      <circle cx={size / 2} cy={drop + 6 + size / 2} r={size / 2 - 1} fill={`url(#${id})`} />
    </svg>
  )
}

export function OrnamentGarland({ compact = false }: { compact?: boolean }) {
  const items: Props[] = compact
    ? [
        { color: '#e03150', left: '68%', drop: 18, size: 26 },
        { color: '#e9c46a', left: '80%', drop: 40, size: 30, delay: 0.6 },
        { color: '#2f9e44', left: '91%', drop: 12, size: 24, delay: 1.1 },
      ]
    : [
        { color: '#e03150', left: '6%', drop: 30 },
        { color: '#e9c46a', left: '16%', drop: 70, size: 28, delay: 0.8 },
        { color: '#2f9e44', left: '27%', drop: 20, size: 40, delay: 0.3 },
        { color: '#e03150', left: '72%', drop: 54, size: 30, delay: 1.2 },
        { color: '#e9c46a', left: '83%', drop: 14, size: 38, delay: 0.5 },
        { color: '#2f9e44', left: '93%', drop: 80, size: 26, delay: 1.6 },
      ]
  return (
    <div className={classes.garland} aria-hidden="true">
      {items.map((o) => (
        <Ornament key={o.left} {...o} />
      ))}
    </div>
  )
}

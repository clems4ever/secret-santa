import classes from './festive.module.css'

/** A wrapped present illustration. */
export function Present({ size = 96 }: { size?: number }) {
  return (
    <svg className={classes.present} width={size} height={size} viewBox="0 0 100 100" aria-hidden="true">
      <defs>
        <linearGradient id="box" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor="#ffffff" />
          <stop offset="1" stopColor="#f1e9e4" />
        </linearGradient>
        <linearGradient id="ribbon" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0" stopColor="#f6d97b" />
          <stop offset="1" stopColor="#d4a72c" />
        </linearGradient>
      </defs>
      <rect x="16" y="44" width="68" height="48" rx="5" fill="url(#box)" />
      <rect x="11" y="32" width="78" height="16" rx="4" fill="#fff" />
      <rect x="44" y="32" width="12" height="60" fill="url(#ribbon)" />
      <path d="M50 32c-8-16-26-18-25-8 1 8 15 8 25 8zm0 0c8-16 26-18 25-8-1 8-15 8-25 8z" fill="url(#ribbon)" />
      <circle cx="50" cy="31" r="5" fill="#d4a72c" />
    </svg>
  )
}

/** Deterministic pseudo-random in [0, 1) so renders are stable. */
export function rand(i: number, k: number): number {
  const x = Math.sin(i * 12.9898 + k * 78.233) * 43758.5453
  return x - Math.floor(x)
}

import { describe, expect, it } from 'vitest'
import { daysUntil, formatDayLong, formatDayShort, formatRelativeDay, parseDay, toDayString } from './dates'

const now = new Date(2026, 11, 1, 23, 30) // Dec 1, 2026, late evening

describe('event dates', () => {
  it('parses and prints calendar days in local time', () => {
    const d = parseDay('2026-12-19')
    expect([d.getFullYear(), d.getMonth(), d.getDate(), d.getHours()]).toEqual([2026, 11, 19, 0])
    expect(toDayString(d)).toBe('2026-12-19')
    expect(toDayString(new Date(2027, 0, 5, 23, 59))).toBe('2027-01-05')
  })

  it('formats full dates per language', () => {
    expect(formatDayLong('2026-12-19', 'en')).toBe('Saturday, December 19, 2026')
    expect(formatDayLong('2026-12-19', 'fr')).toBe('Samedi 19 décembre 2026')
  })

  it('formats short dates and only shows the year when it differs', () => {
    expect(formatDayShort('2026-12-19', 'en', now)).toBe('Sat, Dec 19')
    expect(formatDayShort('2027-01-02', 'en', now)).toBe('Sat, Jan 2, 2027')
    expect(formatDayShort('2026-12-19', 'fr', now)).toBe('Sam. 19 déc.')
  })

  it('counts whole days regardless of the time of day', () => {
    expect(daysUntil('2026-12-01', now)).toBe(0)
    expect(daysUntil('2026-12-02', now)).toBe(1)
    expect(daysUntil('2026-12-19', now)).toBe(18)
    expect(daysUntil('2026-11-28', now)).toBe(-3)
    expect(daysUntil('2027-12-01', now)).toBe(365)
  })

  it('describes the distance in words', () => {
    expect(formatRelativeDay('2026-12-01', 'en', now)).toBe('Today')
    expect(formatRelativeDay('2026-12-02', 'en', now)).toBe('Tomorrow')
    expect(formatRelativeDay('2026-12-19', 'en', now)).toBe('In 18 days')
    expect(formatRelativeDay('2026-11-28', 'en', now)).toBe('3 days ago')
    expect(formatRelativeDay('2026-12-01', 'fr', now)).toBe('Aujourd’hui')
    expect(formatRelativeDay('2026-12-02', 'fr', now)).toBe('Demain')
    expect(formatRelativeDay('2026-12-19', 'fr', now)).toBe('Dans 18 jours')
  })

  it('uses the current time by default', () => {
    expect(daysUntil(toDayString(new Date()))).toBe(0)
    expect(formatRelativeDay(toDayString(new Date()), 'en')).toBe('Today')
    expect(formatDayShort(toDayString(new Date()), 'en')).not.toMatch(/\d{4}/)
  })
})

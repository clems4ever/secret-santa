import { languages, type Language } from './messages'

export const STORAGE_KEY = 'santa.language'

export function isLanguage(value: unknown): value is Language {
  return typeof value === 'string' && (languages as string[]).includes(value)
}

/** The user's own choice wins over the server's default language. */
export function initialLanguage(serverDefault: string | undefined, storage: Pick<Storage, 'getItem'> = localStorage): Language {
  const saved = storage.getItem(STORAGE_KEY)
  if (isLanguage(saved)) return saved
  return isLanguage(serverDefault) ? serverDefault : 'en'
}


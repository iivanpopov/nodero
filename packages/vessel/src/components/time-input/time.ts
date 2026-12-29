export interface TimeParts {
  readonly hour: string
  readonly minute: string
}

export const HOURS: readonly string[] = Array.from({ length: 24 }, (_, index) =>
  String(index).padStart(2, "0"),
)

export const MINUTES: readonly string[] = Array.from({ length: 60 }, (_, index) =>
  String(index).padStart(2, "0"),
)

export const TIME_PATTERN = "([01][0-9]|2[0-3]):[0-5][0-9]"

const TIME_RE = /^([01]\d|2[0-3]):([0-5]\d)$/
const COLON_RE = /^(\d{1,2}):(\d{1,2})$/
const DIGITS_RE = /^(\d{1,4})$/

export const padTimeUnit = (value: number): string => String(value).padStart(2, "0")

export const parseTimeParts = (value: string): TimeParts => {
  const match = TIME_RE.exec(value)
  return match ? { hour: match[1], minute: match[2] } : { hour: "", minute: "" }
}

export const normalizeTime = (raw: string): string | null => {
  const trimmed = raw.trim()
  if (!trimmed) return ""
  if (TIME_RE.test(trimmed)) return trimmed

  const colonMatch = COLON_RE.exec(trimmed)
  if (colonMatch) {
    const hour = Number(colonMatch[1])
    const minute = Number(colonMatch[2])
    if (hour >= 0 && hour <= 23 && minute >= 0 && minute <= 59) {
      return `${padTimeUnit(hour)}:${padTimeUnit(minute)}`
    }
    return null
  }

  const digitsMatch = DIGITS_RE.exec(trimmed)
  if (digitsMatch) {
    const digits = digitsMatch[1]
    const hour = digits.length <= 2 ? Number(digits) : Number(digits.slice(0, -2))
    const minute = digits.length <= 2 ? 0 : Number(digits.slice(-2))
    if (hour >= 0 && hour <= 23 && minute >= 0 && minute <= 59) {
      return `${padTimeUnit(hour)}:${padTimeUnit(minute)}`
    }
  }

  return null
}

export const stepTime = (parts: TimeParts, editHour: boolean, delta: number): string => {
  const currentHour = parts.hour ? Number(parts.hour) : 0
  const currentMinute = parts.minute ? Number(parts.minute) : 0
  const nextHour = editHour ? (currentHour + delta + 24) % 24 : currentHour
  const nextMinute = editHour ? currentMinute : (currentMinute + delta + 60) % 60
  return `${padTimeUnit(nextHour)}:${padTimeUnit(nextMinute)}`
}

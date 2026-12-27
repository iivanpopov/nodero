const relativeTimeFormatter = new Intl.RelativeTimeFormat(undefined, {
  numeric: "auto",
})

const fullDateTimeFormatter = new Intl.DateTimeFormat(undefined, {
  dateStyle: "medium",
  timeStyle: "medium",
})

const RELATIVE_UNITS: ReadonlyArray<{ unit: Intl.RelativeTimeFormatUnit; seconds: number }> = [
  { unit: "year", seconds: 60 * 60 * 24 * 365 },
  { unit: "month", seconds: 60 * 60 * 24 * 30 },
  { unit: "week", seconds: 60 * 60 * 24 * 7 },
  { unit: "day", seconds: 60 * 60 * 24 },
  { unit: "hour", seconds: 60 * 60 },
  { unit: "minute", seconds: 60 },
]

export const formatRelativeTime = (value: string | null | undefined, nowMs: number): string => {
  if (!value) return "Never"
  const timestamp = new Date(value).getTime()
  if (Number.isNaN(timestamp)) return "—"

  const diffSeconds = Math.round((timestamp - nowMs) / 1000)
  if (Math.abs(diffSeconds) < 45) return "Just now"

  for (const { unit, seconds } of RELATIVE_UNITS) {
    if (Math.abs(diffSeconds) >= seconds) {
      return relativeTimeFormatter.format(Math.round(diffSeconds / seconds), unit)
    }
  }

  return relativeTimeFormatter.format(diffSeconds, "second")
}

export const formatFullDateTime = (value: string | null | undefined): string => {
  if (!value) return "Never"
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return "—"
  return fullDateTimeFormatter.format(date)
}

export const formatShortUuid = (deviceId: string): string => deviceId.slice(0, 8)

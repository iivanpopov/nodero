import type { RulePayloadDTO, ScheduleDTO, ScheduleWindow } from "#api"

export type ScheduleChoice = "inherit" | "always" | number

type ScheduleFields = Pick<RulePayloadDTO, "schedule_id" | "clear_schedule">

export const scheduleChoice = (source?: ScheduleFields | null): ScheduleChoice =>
  source?.clear_schedule ? "always" : (source?.schedule_id ?? "inherit")

export const scheduleFields = (choice: ScheduleChoice): ScheduleFields =>
  typeof choice === "number" ? { schedule_id: choice } : { clear_schedule: choice === "always" }

export const normalizeTimezone = (timezone: string) =>
  timezone === "Europe/Kiev" ? "Europe/Kyiv" : timezone

export const dayLabel = (day: string) => day.slice(0, 1).toUpperCase() + day.slice(1)
export const describeDays = (days: string[]) => {
  if (days.length === 7) return "Every day"
  if (days.join(",") === "mon,tue,wed,thu,fri") return "Mon – Fri"
  return days.map(dayLabel).join(", ")
}

export const groupIntervalsByDays = (windows: ScheduleWindow[]) =>
  Object.values(Object.groupBy(windows, (interval) => interval.days?.join(",") ?? "")).filter(
    (intervals): intervals is ScheduleWindow[] => Boolean(intervals?.length),
  )

export const describeIntervalSummary = (intervals: ScheduleWindow[]) => {
  if (intervals.length === 0) return ""
  const sorted = intervals.toSorted((a, b) => a.start.localeCompare(b.start))
  const range = `${sorted[0].start}–${sorted.at(-1)?.end ?? ""}`
  return sorted.length === 1 ? range : `${range}, ${sorted.length} intervals`
}

export const describeSchedule = (schedule: ScheduleDTO) => {
  const groups = groupIntervalsByDays(schedule.windows ?? [])
  const summary = groups
    .map(
      (intervals) =>
        `${describeDays(intervals[0].days ?? [])}, ${describeIntervalSummary(intervals)}`,
    )
    .join("; ")
  return summary ? `${summary} (${schedule.timezone})` : schedule.timezone
}
export const minutes = (time: string) => {
  const parts = time.split(":").map(Number)
  return parts[0] * 60 + parts[1]
}

const isClock = (time: string) => /^(?:[01]\d|2[0-3]):[0-5]\d$/.test(time)

export const validateIntervals = (windows: ScheduleWindow[]) => {
  if (windows.length === 0) return "Add at least one time interval."
  for (const index of windows.keys()) {
    const interval = windows[index]

    if (!interval.days?.length) return "Select days for every interval."
    if (
      !isClock(interval.start) ||
      (!isClock(interval.end) && interval.end !== "24:00") ||
      interval.start >= interval.end
    ) {
      return "Each interval must end after it starts."
    }
    if (
      windows
        .slice(0, index)
        .some(
          (other) =>
            other.days?.some((day) => interval.days?.includes(day)) &&
            other.start < interval.end &&
            interval.start < other.end,
        )
    ) {
      return "Intervals on the same day cannot overlap."
    }
  }
  return ""
}

import type { ScheduleDTO, ScheduleWindow } from "#api"

export const dayLabel = (day: string) => day.slice(0, 1).toUpperCase() + day.slice(1)
export const describeDays = (days: string[]) => {
  if (days.length === 7) return "Every day"
  if (days.join(",") === "mon,tue,wed,thu,fri") return "Mon – Fri"
  return days.map(dayLabel).join(", ")
}

export const groupSlotsByDays = (windows: ScheduleWindow[]) =>
  Object.values(Object.groupBy(windows, (slot) => slot.days?.join(",") ?? "")).filter(
    (slots): slots is ScheduleWindow[] => Boolean(slots?.length),
  )

export const describeSlotSummary = (slots: ScheduleWindow[]) => {
  if (slots.length === 0) return ""
  const sorted = slots.toSorted((a, b) => a.start.localeCompare(b.start))
  const range = `${sorted[0].start}–${sorted.at(-1)?.end ?? ""}`
  return sorted.length === 1 ? range : `${range} · ${sorted.length} slots`
}

export const describeSchedule = (schedule: ScheduleDTO) => {
  const groups = groupSlotsByDays(schedule.windows ?? [])
  const summary = groups
    .map((slots) => `${describeDays(slots[0].days ?? [])}, ${describeSlotSummary(slots)}`)
    .join("; ")
  return summary ? `${summary} (${schedule.timezone})` : schedule.timezone
}
export const minutes = (time: string) => {
  const parts = time.split(":").map(Number)
  return parts[0] * 60 + parts[1]
}

const clock = (value: number) =>
  [Math.floor(value / 60), value % 60].map((part) => String(part).padStart(2, "0")).join(":")

export const generateSlots = (
  start: string,
  duration: number,
  gap: number,
  count: number,
  days: string[],
): ScheduleWindow[] => {
  const first = minutes(start)
  if (
    days.length === 0 ||
    ![first, duration, gap, count].every(Number.isInteger) ||
    first < 0 ||
    duration < 1 ||
    gap < 0 ||
    count < 1 ||
    first + count * duration + (count - 1) * gap > 1440
  ) {
    return []
  }
  return Array.from({ length: count }, (_, i) => {
    const from = first + i * (duration + gap)
    return { days: [...days], start: clock(from), end: clock(from + duration) }
  })
}

export const validateSlots = (windows: ScheduleWindow[]) => {
  if (windows.length === 0) return "Add at least one time slot."
  for (const index of windows.keys()) {
    const slot = windows[index]

    if (!slot.days?.length) return "Select days for every slot."
    if (!slot.start || !slot.end || slot.start >= slot.end) {
      return "Each slot must end after it starts."
    }
    if (
      windows
        .slice(0, index)
        .some(
          (other) =>
            other.days?.some((day) => slot.days?.includes(day)) &&
            other.start < slot.end &&
            slot.start < other.end,
        )
    ) {
      return "Slots on the same day cannot overlap."
    }
  }
  return ""
}

import type { RulePayloadDTO, ScheduleDTO, ScheduleWindow } from "#api"

import type { ScheduleChoice } from "./schedule.ts"
import { WEEKDAYS } from "../constants/schedule.ts"
import { normalizeTimezone, scheduleChoice, scheduleFields, validateIntervals } from "./schedule.ts"

type Assignment = Pick<RulePayloadDTO, "schedule_id" | "clear_schedule" | "schedule">

const emptyInterval = (days?: string[] | null) => ({
  days: days?.length ? [...days] : WEEKDAYS.slice(0, 5),
  start: "",
  end: "",
})

export class ScheduleDraft {
  name = $state("")
  timezone = $state(normalizeTimezone(Intl.DateTimeFormat().resolvedOptions().timeZone))
  windows = $state<ScheduleWindow[]>([])

  constructor(schedule?: ScheduleDTO) {
    if (schedule) {
      this.name = schedule.name
      this.timezone = normalizeTimezone(schedule.timezone)
      this.windows = (schedule.windows ?? []).map((window) => ({
        start: window.start,
        end: window.end,
        days: [...(window.days ?? [])],
      }))
    } else {
      this.windows = [emptyInterval()]
    }
  }

  addInterval() {
    const days = this.windows.at(-1)?.days
    this.windows.push(emptyInterval(days))
  }

  validate() {
    return this.name.trim() ? validateIntervals(this.windows) : "Enter a schedule name."
  }

  payload() {
    return {
      name: this.name.trim(),
      timezone: this.timezone,
      windows: $state.snapshot(this.windows),
    }
  }
}

export class ScheduleAssignment {
  private readonly initial: ScheduleChoice
  choice = $state<ScheduleChoice | "new">("inherit")
  draft = new ScheduleDraft()

  constructor(source?: Assignment | null) {
    this.initial = scheduleChoice(source)
    this.choice = this.initial
  }

  validate() {
    return this.choice === "new" ? this.draft.validate() : ""
  }

  payload(): Assignment {
    if (this.choice === this.initial) return {}
    if (this.choice === "new") return { schedule: this.draft.payload() }
    return scheduleFields(this.choice)
  }
}

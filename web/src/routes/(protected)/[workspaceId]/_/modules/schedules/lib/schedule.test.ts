import { describe, expect, it } from "vite-plus/test"

import { validateIntervals } from "./schedule.ts"

describe("validateIntervals", () => {
  it("Should require a complete interval within one day", () => {
    const interval = { days: ["sun"], start: "23:00", end: "24:00" }
    expect(validateIntervals([interval])).toBe("")
    expect(validateIntervals([])).toBeTruthy()
    expect(validateIntervals([{ ...interval, days: [] }])).toBeTruthy()
    for (const end of ["", "01:00", "23:00", "24:01", "23:99"]) {
      expect(validateIntervals([{ ...interval, end }])).toBeTruthy()
    }
  })
  it("Should reject overlap only for intersecting weekday sets", () => {
    const first = { days: ["mon", "tue"], start: "10:00", end: "11:00" }
    expect(validateIntervals([first, { ...first, days: ["wed"] }])).toBe("")
    expect(validateIntervals([first, { ...first, days: ["tue", "wed"] }])).toMatch(/overlap/)
    expect(validateIntervals([first, { ...first, start: "11:00", end: "12:00" }])).toBe("")
  })
})

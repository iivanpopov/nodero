import { describe, expect, it } from "vite-plus/test"

import { generateSlots, validateSlots } from "./schedule.ts"

describe("generateSlots", () => {
  it("Should keep breaks out of explicit windows", () => {
    expect(
      generateSlots("10:00", 110, 10, 4, ["mon"]).map((slot) => [slot.start, slot.end]),
    ).toEqual([
      ["10:00", "11:50"],
      ["12:00", "13:50"],
      ["14:00", "15:50"],
      ["16:00", "17:50"],
    ])
  })
  it("Should allow midnight only at the end of the day", () => {
    expect(generateSlots("23:00", 60, 0, 1, ["sun"])[0].end).toBe("24:00")
    expect(generateSlots("23:00", 61, 0, 1, ["sun"])).toEqual([])
    expect(generateSlots("23:00", 10, 15, 1.5, ["sun"])).toEqual([])
  })
})
describe("validateSlots", () => {
  it("Should reject overlap only for intersecting weekday sets", () => {
    const first = { days: ["mon", "tue"], start: "10:00", end: "11:00" }
    expect(validateSlots([first, { ...first, days: ["wed"] }])).toBe("")
    expect(validateSlots([first, { ...first, days: ["tue", "wed"] }])).toMatch(/overlap/)
    expect(validateSlots([first, { ...first, start: "11:00", end: "12:00" }])).toBe("")
  })
})

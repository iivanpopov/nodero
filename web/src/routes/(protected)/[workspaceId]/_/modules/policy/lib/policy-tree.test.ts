import { describe, expect, it } from "vite-plus/test"

import type { GroupStateDTO, PolicyStateDTO } from "#api"

import { buildPolicyTree, toggledBinding } from "./policy-tree.ts"

const assigned: PolicyStateDTO = {
  assigned: true,
  inherited_on: false,
  binding: { override: "on" },
  reason: "Active",
}

const group = (id: number, state: PolicyStateDTO): GroupStateDTO => ({
  group: {
    id,
    name: String(id),
    workspace_id: 1,
    is_active: true,
    created_at: "",
    updated_at: "",
    parent_id: id > 1 ? id - 1 : undefined,
  },
  state,
})

const tree = (...states: PolicyStateDTO[]) =>
  buildPolicyTree({
    groups: states.map((state, i) => group(i + 1, state)),
    rules: [],
    compiled_count: 0,
  })[0]

describe("Policy tree", () => {
  it("keeps assignment separate from current activity", () => {
    const scheduled: PolicyStateDTO = {
      ...assigned,
      reason: "Off: schedule",
      schedule_id: 4,
      binding: { override: "on", schedule_id: 4 },
    }
    const parent = tree(assigned, scheduled)
    expect(parent.visual).toBe("on")
    expect(parent.children[0].state).toBe(scheduled)
    expect(toggledBinding(parent.state)).toEqual({ override: "inherit" })
    expect(scheduled.binding.schedule_id).toBe(4)
  })

  it("shows an inherited assignment even outside its schedule", () => {
    const child = tree(assigned, {
      ...assigned,
      inherited_on: true,
      reason: "Off: schedule",
      binding: { override: "inherit" },
    }).children[0]
    expect(child.visual).toBe("inherited")
    expect(toggledBinding(child.state)).toEqual({ override: "off" })
  })

  it("toggles only the group's own assignment when descendants differ", () => {
    const off: PolicyStateDTO = {
      ...assigned,
      assigned: false,
      inherited_on: true,
      reason: "Off: device",
      binding: { override: "off" },
    }
    const parent = tree(assigned, assigned, off)
    expect(parent.visual).toBe("indeterminate")
    expect(toggledBinding(parent.state)).toEqual({ override: "inherit" })
    expect(toggledBinding(parent.children[0].children[0].state)).toEqual({ override: "inherit" })
    expect(toggledBinding(tree({ ...off, inherited_on: false }, assigned).state)).toEqual({
      override: "on",
    })
  })

  it("drops schedule fields when explicitly turning off an assigned child", () => {
    expect(
      toggledBinding({
        ...assigned,
        inherited_on: true,
        binding: { override: "on", clear_schedule: true },
      }),
    ).toEqual({ override: "off" })
  })
})

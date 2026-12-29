import { describe, expect, it } from "vite-plus/test"

import type { BindingDTO, GroupStateDTO, PolicyStateDTO } from "#api"

import { buildPolicyTree, getPolicyUpdates } from "./policy-tree.ts"

const ON: BindingDTO = { override: "on" }
const INHERIT: BindingDTO = { override: "inherit" }

const group = (
  id: number,
  binding: BindingDTO,
  reason: PolicyStateDTO["reason"] = "Active",
): GroupStateDTO => ({
  group: {
    id,
    name: String(id),
    workspace_id: 1,
    is_active: true,
    created_at: "",
    updated_at: "",
    parent_id: id > 1 ? id - 1 : undefined,
  },
  state: {
    inherited_on: id > 1 && reason !== "Off: device group",
    active: reason === "Active",
    binding,
    reason,
  },
})

const tree = (groups: GroupStateDTO[], pending = new Map<string, BindingDTO>()) =>
  buildPolicyTree({ groups, rules: [], compiled_count: 0 }, false, pending)[0]

describe("Policy tree", () => {
  it("Should clear the entire inherited branch while the group override is saving", () => {
    const groups = [group(1, ON), group(2, INHERIT), group(3, INHERIT)]
    const chrome = tree(groups).children[0]
    const [update] = getPolicyUpdates(chrome, false)
    const pending = new Map([[update.node.key, update.binding]])
    const disabled = tree(groups, pending).children[0]
    expect(disabled.visual).toBe("off")
    expect(disabled.children[0].visual).toBe("off")
    expect(getPolicyUpdates(disabled, false)[0].binding).toEqual(INHERIT)
  })

  it("Should switch a directly enabled child off without losing its schedule", () => {
    const scheduled = { ...ON, schedule_id: 4 }
    const child = tree([group(1, ON), group(2, scheduled, "Off: schedule")]).children[0]
    expect(child.visual).toBe("on")
    const [update] = getPolicyUpdates(child, false)
    expect(update.binding).toEqual({ ...scheduled, override: "off" })
    const disabled = tree([group(1, ON), group(2, update.binding, "Off: device group")]).children[0]
    expect(getPolicyUpdates(disabled, false)[0].binding).toEqual(scheduled)
  })

  it("Should distinguish a group exclusion on a device from an inactive schedule", () => {
    const scheduled = tree([group(1, INHERIT), group(2, INHERIT, "Off: schedule")])
    expect(scheduled.children[0].visual).toBe("inherited")
    const disabled = tree([group(1, INHERIT), group(2, INHERIT, "Off: device group")])
    expect(disabled.children[0].visual).toBe("off")
    expect(getPolicyUpdates(disabled.children[0], true)[0].binding).toEqual(ON)
    expect(getPolicyUpdates(disabled, true)).toEqual([{ node: disabled, binding: ON }])
  })
})

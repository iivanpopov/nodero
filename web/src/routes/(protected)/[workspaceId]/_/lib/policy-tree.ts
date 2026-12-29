import type { BindingDTO, PolicyResponseBody, PolicyStateDTO, RuleDTO, RuleGroupDTO } from "#api"

export type CheckVisual = "on" | "inherited" | "indeterminate" | "off"

export interface PolicyNode {
  key: string
  target: "group" | "rule"
  item: RuleGroupDTO | RuleDTO
  state: PolicyStateDTO
  children: PolicyNode[]
  visual: CheckVisual
}

const checkVisual = (
  override: BindingDTO["override"],
  inheritedOn: boolean,
  children: PolicyNode[],
): CheckVisual => {
  if (children.length > 0) {
    if (children.every((child) => child.visual === "off")) return "off"
    if (children.some((child) => child.visual === "off" || child.visual === "indeterminate")) {
      return "indeterminate"
    }
  } else if (override === "off" || (override === "inherit" && !inheritedOn)) {
    return "off"
  }
  return override === "inherit" && inheritedOn ? "inherited" : "on"
}

export const buildPolicyTree = (
  policy: PolicyResponseBody | undefined,
  showRules: boolean,
  pending: ReadonlyMap<string, BindingDTO>,
) => {
  const groups = Object.groupBy(policy?.groups ?? [], (entry) => entry.group.parent_id ?? 0)
  const rules = Object.groupBy(showRules ? (policy?.rules ?? []) : [], (entry) => entry.group_id)

  const branch = (parentId: number, pendingParent?: boolean): PolicyNode[] => {
    const node = (
      target: PolicyNode["target"],
      item: PolicyNode["item"],
      state: PolicyStateDTO,
    ): PolicyNode => {
      const key = `${target}:${item.id}`
      const update = pending.get(key)
      const binding = update ?? state.binding
      const inheritedOn = pendingParent ?? state.inherited_on
      const selected = binding.override === "inherit" ? inheritedOn : binding.override === "on"
      const preview = update || pendingParent !== undefined ? selected : undefined
      const children = target === "group" ? branch(item.id, preview) : []
      return {
        key,
        target,
        item,
        state: { ...state, binding },
        children,
        visual: checkVisual(binding.override, inheritedOn, children),
      }
    }

    return [
      ...(groups[parentId] ?? []).map((entry) => node("group", entry.group, entry.state)),
      ...(rules[parentId] ?? []).map((entry) => node("rule", entry.rule, entry.state)),
    ]
  }
  return branch(0)
}

export const getPolicyUpdates = (selected: PolicyNode, device: boolean) => {
  const on = selected.visual === "off" || selected.visual === "indeterminate"
  const updates = new Map<string, { node: PolicyNode; binding: BindingDTO }>()
  const visit = (node: PolicyNode) => {
    const { binding, inherited_on } = node.state
    // WHY: A device can inherit different defaults for each subgroup. Selecting a whole branch must cover them all.
    const inherit =
      node !== selected || (on === inherited_on && !(device && node.children.length > 0))
    const explicit = on ? "on" : "off"
    const override = inherit && !binding.schedule_id ? "inherit" : explicit
    if (override !== binding.override) {
      updates.set(node.key, { node, binding: { ...binding, override } })
    }
    node.children.forEach(visit)
  }
  visit(selected)
  return [...updates.values()]
}

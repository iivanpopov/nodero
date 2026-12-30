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

const checkVisual = (state: PolicyStateDTO, children: PolicyNode[]): CheckVisual => {
  if (
    children.some(
      (child) => child.visual === "indeterminate" || child.state.assigned !== state.assigned,
    )
  ) {
    return "indeterminate"
  }
  if (!state.assigned) return "off"
  return state.binding.override === "inherit" ? "inherited" : "on"
}

export const buildPolicyTree = (policy: PolicyResponseBody | undefined) => {
  const groups = Object.groupBy(policy?.groups ?? [], (entry) => entry.group.parent_id ?? 0)
  const rules = Object.groupBy(policy?.rules ?? [], (entry) => entry.group_id)

  const branch = (parentId: number): PolicyNode[] => {
    const node = (
      target: PolicyNode["target"],
      item: PolicyNode["item"],
      state: PolicyStateDTO,
    ): PolicyNode => {
      const children = target === "group" ? branch(item.id) : []
      return {
        key: `${target}:${item.id}`,
        target,
        item,
        state,
        children,
        visual: checkVisual(state, children),
      }
    }
    return [
      ...(groups[parentId] ?? []).map((entry) => node("group", entry.group, entry.state)),
      ...(rules[parentId] ?? []).map((entry) => node("rule", entry.rule, entry.state)),
    ]
  }
  return branch(0)
}

// WHY: A mixed checkmark describes descendants. Only toggle this node's assignment.
export const toggledBinding = ({ assigned, inherited_on }: PolicyStateDTO): BindingDTO => {
  if (assigned !== inherited_on) return { override: "inherit" }
  return { override: assigned ? "off" : "on" }
}

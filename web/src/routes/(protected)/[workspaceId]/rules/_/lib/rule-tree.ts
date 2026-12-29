import type { RuleDTO, RuleGroupDTO } from "#api"

export interface RuleGroupNode {
  group: RuleGroupDTO
  children: RuleGroupNode[]
  rules: RuleDTO[]
}

export const buildRuleTree = (
  groups: readonly RuleGroupDTO[],
  rules: readonly RuleDTO[],
): { roots: RuleGroupNode[]; unassigned: RuleDTO[] } => {
  const nodes = new Map<number, RuleGroupNode>()
  for (const group of groups) {
    nodes.set(group.id, { group, children: [], rules: [] })
  }

  const roots: RuleGroupNode[] = []
  for (const group of groups) {
    const node = nodes.get(group.id)
    if (!node) continue
    const parent = group.parent_id ? nodes.get(group.parent_id) : undefined
    if (parent) {
      parent.children.push(node)
    } else {
      roots.push(node)
    }
  }

  const unassigned: RuleDTO[] = []
  for (const rule of rules) {
    let placed = false
    for (const groupId of rule.group_ids ?? []) {
      const node = nodes.get(groupId)
      if (node) {
        node.rules.push(rule)
        placed = true
      }
    }
    if (!placed) {
      unassigned.push(rule)
    }
  }

  return { roots, unassigned }
}

const ruleReferencesVariable = (rule: RuleDTO, varName: string): boolean => {
  const pattern = rule.condition.path?.pattern
  if (!pattern || !varName) return false
  const needle = `{{${varName}}}`
  return pattern.includes(needle)
}

export const collectMatchingRuleGroups = (
  groups: readonly RuleGroupDTO[],
  rules: readonly RuleDTO[],
  varName: string,
): { ruleIds: Set<number>; groupIds: Set<number> } => {
  const ruleIds = new Set<number>()
  const groupIds = new Set<number>()
  if (!varName) return { ruleIds, groupIds }

  const parentById = new Map<number, number | null>()
  for (const group of groups) {
    parentById.set(group.id, group.parent_id ?? null)
  }

  for (const rule of rules) {
    if (!ruleReferencesVariable(rule, varName)) continue
    ruleIds.add(rule.id)
    for (const groupId of rule.group_ids ?? []) {
      let current: number | null = groupId
      const seen = new Set<number>()
      while (current !== null && !seen.has(current) && parentById.has(current)) {
        seen.add(current)
        groupIds.add(current)
        current = parentById.get(current) ?? null
      }
    }
  }

  return { ruleIds, groupIds }
}

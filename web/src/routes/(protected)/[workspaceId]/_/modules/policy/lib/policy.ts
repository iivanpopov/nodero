import type { BindingDTO, ScheduleInputDTO } from "#api"
import {
  deleteApiV1WorkspacesWorkspaceIdPoliciesScopeIdRuleGroupsRuleGroupIdDescendants,
  getApiV1WorkspacesWorkspaceIdPoliciesScopeIdQueryOptions,
  putApiV1WorkspacesWorkspaceIdPoliciesScopeIdTargetTargetId,
  putApiV1WorkspacesWorkspaceIdRuleGroupsIdPolicy,
} from "#api"
import { queryClient } from "#common/lib/query-client.ts"
import { invalidatePolicyPreviews } from "#routes/(protected)/[workspaceId]/_/lib/policy-cache.ts"

export interface PolicyLabels {
  readonly owner: string
  readonly apply: string
  readonly turnOff: string
  readonly showTurnOff: (hasParent: boolean) => boolean
  readonly inherit: (hasParent: boolean) => string
  readonly inheritHint: (hasParent: boolean, inheritedOn: boolean) => string
}

const policyQuery = (workspaceId: number, scope: "device" | "device-group", id: number) => ({
  ...getApiV1WorkspacesWorkspaceIdPoliciesScopeIdQueryOptions({
    path: { workspace_id: workspaceId, scope, id },
  }),
  staleTime: 0,
  refetchInterval: 30_000,
})

export interface PolicyAdapter {
  readonly workspaceId: number
  readonly query: ReturnType<typeof policyQuery>
  readonly resetDescendants: (ruleGroupId: number) => Promise<unknown>
  readonly labels: PolicyLabels
  readonly save: (
    target: "group" | "rule",
    targetId: number,
    binding: BindingDTO,
  ) => Promise<unknown>
  readonly refresh: () => Promise<void>
}

export const saveRuleGroupPolicy = (
  workspaceId: number,
  ruleGroupId: number,
  body: ScheduleInputDTO,
) =>
  putApiV1WorkspacesWorkspaceIdRuleGroupsIdPolicy({
    path: { workspace_id: workspaceId, id: ruleGroupId },
    body,
  })

const DEVICE_GROUP_LABELS: PolicyLabels = {
  owner: "All devices in this group",
  apply: "Apply to this group",
  turnOff: "Turn off for this group",
  showTurnOff: (hasParent) => hasParent,
  inherit: (hasParent) => (hasParent ? "Inherit from parent group" : "Not applied (default)"),
  inheritHint: (hasParent, inheritedOn) => {
    if (!hasParent) return inheritedOn ? "Applied by default." : ""
    return inheritedOn ? "From parent group: applied." : "From parent group: not applied."
  },
}

const DEVICE_LABELS: PolicyLabels = {
  owner: "This device",
  apply: "Apply to this device",
  turnOff: "Turn off on this device",
  showTurnOff: () => true,
  inherit: () => "Use group settings",
  inheritHint: (_hasParent, inheritedOn) =>
    inheritedOn ? "From device group: applied." : "From device group: not applied.",
}

export const deviceGroupPolicy = (workspaceId: number, deviceGroupId: number): PolicyAdapter => ({
  workspaceId,
  query: policyQuery(workspaceId, "device-group", deviceGroupId),
  resetDescendants: (ruleGroupId) =>
    deleteApiV1WorkspacesWorkspaceIdPoliciesScopeIdRuleGroupsRuleGroupIdDescendants({
      path: {
        workspace_id: workspaceId,
        scope: "device-group",
        id: deviceGroupId,
        rule_group_id: ruleGroupId,
      },
    }),
  labels: DEVICE_GROUP_LABELS,
  save: (target, targetId, body) =>
    putApiV1WorkspacesWorkspaceIdPoliciesScopeIdTargetTargetId({
      path: {
        workspace_id: workspaceId,
        scope: "device-group",
        id: deviceGroupId,
        target: target === "group" ? "rule-group" : "rule",
        target_id: targetId,
      },
      body,
    }),
  refresh: () => invalidatePolicyPreviews(workspaceId),
})

export const devicePolicy = (workspaceId: number, deviceId: number): PolicyAdapter => {
  const query = policyQuery(workspaceId, "device", deviceId)
  return {
    workspaceId,
    query,
    resetDescendants: (ruleGroupId) =>
      deleteApiV1WorkspacesWorkspaceIdPoliciesScopeIdRuleGroupsRuleGroupIdDescendants({
        path: {
          workspace_id: workspaceId,
          scope: "device",
          id: deviceId,
          rule_group_id: ruleGroupId,
        },
      }),
    labels: DEVICE_LABELS,
    save: (target, targetId, body) =>
      putApiV1WorkspacesWorkspaceIdPoliciesScopeIdTargetTargetId({
        path: {
          workspace_id: workspaceId,
          scope: "device",
          id: deviceId,
          target: target === "group" ? "rule-group" : "rule",
          target_id: targetId,
        },
        body,
      }),
    refresh: async () => {
      await queryClient.invalidateQueries({ queryKey: query.queryKey })
    },
  }
}

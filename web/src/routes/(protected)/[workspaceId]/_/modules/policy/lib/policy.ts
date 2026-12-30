import type { BindingDTO } from "#api"
import {
  getApiV1WorkspacesWorkspaceIdPoliciesScopeIdQueryKey,
  getApiV1WorkspacesWorkspaceIdPoliciesScopeIdQueryOptions,
  getApiV1WorkspacesWorkspaceIdRuleGroupsQueryKey,
  getApiV1WorkspacesWorkspaceIdSchedulesQueryKey,
  putApiV1WorkspacesWorkspaceIdDeviceGroupsIdPoliciesRuleGroupsRuleGroupId,
  putApiV1WorkspacesWorkspaceIdDeviceGroupsIdPoliciesRulesRuleId,
  putApiV1WorkspacesWorkspaceIdDevicesIdPoliciesRuleGroupsRuleGroupId,
  putApiV1WorkspacesWorkspaceIdDevicesIdPoliciesRulesRuleId,
  putApiV1WorkspacesWorkspaceIdRuleGroupsIdPolicy,
} from "#api"
import { queryClient } from "#common/lib/query-client.ts"

export interface PolicyLabels {
  readonly owner: string
  readonly apply: string
  readonly turnOff: string
  readonly inherit: (hasParent: boolean) => string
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
  readonly preferExplicitBranch: boolean
  readonly labels: PolicyLabels
  readonly save: (
    target: "group" | "rule",
    targetId: number,
    binding: BindingDTO,
  ) => Promise<unknown>
  readonly refresh: () => Promise<void>
}

export const sanitizeBinding = (binding: BindingDTO): BindingDTO => {
  if (binding.override !== "on") return { override: binding.override }
  if (binding.clear_schedule) return { override: "on", clear_schedule: true }
  if (binding.schedule_id) return { override: "on", schedule_id: binding.schedule_id }
  return { override: "on" }
}

export const saveRuleGroupPolicy = (
  workspaceId: number,
  ruleGroupId: number,
  isActive: boolean,
  scheduleId?: number,
  clearSchedule = false,
) => {
  let body: { is_active: boolean; schedule_id?: number; clear_schedule?: boolean } = {
    is_active: false,
  }
  if (isActive) {
    if (clearSchedule) body = { is_active: true, clear_schedule: true }
    else if (scheduleId) body = { is_active: true, schedule_id: scheduleId }
    else body = { is_active: true }
  }

  return putApiV1WorkspacesWorkspaceIdRuleGroupsIdPolicy({
    path: { workspace_id: workspaceId, id: ruleGroupId },
    body,
  })
}

export const refreshPolicies = async (workspaceId: number) => {
  const path = { workspace_id: workspaceId }
  const policyKey = getApiV1WorkspacesWorkspaceIdPoliciesScopeIdQueryKey({
    path: { ...path, scope: "device", id: 0 },
  })
  await queryClient.invalidateQueries({ queryKey: [{ url: policyKey[0].url, params: path }] })
}

export const refreshSchedules = async (workspaceId: number) => {
  const path = { workspace_id: workspaceId }
  await Promise.all([
    refreshPolicies(workspaceId),
    queryClient.invalidateQueries({
      queryKey: getApiV1WorkspacesWorkspaceIdRuleGroupsQueryKey({ path }),
    }),
    queryClient.invalidateQueries({
      queryKey: getApiV1WorkspacesWorkspaceIdSchedulesQueryKey({ path }),
    }),
  ])
}

const DEVICE_GROUP_LABELS: PolicyLabels = {
  owner: "All devices in this group",
  apply: "Apply to this group",
  turnOff: "Turn off for this group",
  inherit: (hasParent) => (hasParent ? "Inherit from parent group" : "Use default"),
}

const DEVICE_LABELS: PolicyLabels = {
  owner: "This device",
  apply: "Apply to this device",
  turnOff: "Turn off on this device",
  inherit: () => "Use group settings",
}

export const deviceGroupPolicy = (workspaceId: number, deviceGroupId: number): PolicyAdapter => ({
  workspaceId,
  query: policyQuery(workspaceId, "device-group", deviceGroupId),
  preferExplicitBranch: false,
  labels: DEVICE_GROUP_LABELS,
  save: (target, targetId, binding) => {
    const body = sanitizeBinding(binding)
    if (target === "group") {
      return putApiV1WorkspacesWorkspaceIdDeviceGroupsIdPoliciesRuleGroupsRuleGroupId({
        path: { workspace_id: workspaceId, id: deviceGroupId, rule_group_id: targetId },
        body,
      })
    }
    return putApiV1WorkspacesWorkspaceIdDeviceGroupsIdPoliciesRulesRuleId({
      path: { workspace_id: workspaceId, id: deviceGroupId, rule_id: targetId },
      body,
    })
  },
  refresh: () => refreshPolicies(workspaceId),
})

export const devicePolicy = (workspaceId: number, deviceId: number): PolicyAdapter => {
  const query = policyQuery(workspaceId, "device", deviceId)
  return {
    workspaceId,
    query,
    preferExplicitBranch: true,
    labels: DEVICE_LABELS,
    save: (target, targetId, binding) => {
      const body = sanitizeBinding(binding)
      if (target === "group") {
        return putApiV1WorkspacesWorkspaceIdDevicesIdPoliciesRuleGroupsRuleGroupId({
          path: { workspace_id: workspaceId, id: deviceId, rule_group_id: targetId },
          body,
        })
      }
      return putApiV1WorkspacesWorkspaceIdDevicesIdPoliciesRulesRuleId({
        path: { workspace_id: workspaceId, id: deviceId, rule_id: targetId },
        body,
      })
    },
    refresh: async () => {
      await queryClient.invalidateQueries({ queryKey: query.queryKey })
    },
  }
}

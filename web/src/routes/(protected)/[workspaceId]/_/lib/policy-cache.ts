import {
  getApiV1WorkspacesWorkspaceIdPoliciesScopeIdQueryKey,
  getApiV1WorkspacesWorkspaceIdRulesQueryKey,
  getApiV1WorkspacesWorkspaceIdRuleGroupsQueryKey,
  getApiV1WorkspacesWorkspaceIdSchedulesQueryKey,
} from "#api"
import { queryClient } from "#common/lib/query-client.ts"

export const invalidatePolicyPreviews = async (workspaceId: number) => {
  const path = { workspace_id: workspaceId }
  const policyKey = getApiV1WorkspacesWorkspaceIdPoliciesScopeIdQueryKey({
    path: { ...path, scope: "device", id: 0 },
  })
  await queryClient.invalidateQueries({ queryKey: [{ url: policyKey[0].url, params: path }] })
}

export const invalidatePolicyData = async (
  workspaceId: number,
  { rules = true, schedules = true } = {},
) => {
  const path = { workspace_id: workspaceId }
  await Promise.all([
    invalidatePolicyPreviews(workspaceId),
    queryClient.invalidateQueries({
      queryKey: getApiV1WorkspacesWorkspaceIdRuleGroupsQueryKey({ path }),
    }),
    ...(rules
      ? [
          queryClient.invalidateQueries({
            queryKey: getApiV1WorkspacesWorkspaceIdRulesQueryKey({ path }),
          }),
        ]
      : []),
    ...(schedules
      ? [
          queryClient.invalidateQueries({
            queryKey: getApiV1WorkspacesWorkspaceIdSchedulesQueryKey({ path }),
          }),
        ]
      : []),
  ])
}

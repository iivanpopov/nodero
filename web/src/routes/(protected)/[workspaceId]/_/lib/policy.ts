import {
  getApiV1WorkspacesWorkspaceIdPoliciesScopeIdQueryOptions,
  getApiV1WorkspacesWorkspaceIdPoliciesScopeIdQueryKey,
  getApiV1WorkspacesWorkspaceIdRuleGroupsQueryKey,
  getApiV1WorkspacesWorkspaceIdSchedulesQueryKey,
} from "#api"
import { queryClient } from "#common/lib/query-client.ts"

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

export const policyQuery = (workspaceId: number, scope: "device" | "device-group", id: number) => ({
  ...getApiV1WorkspacesWorkspaceIdPoliciesScopeIdQueryOptions({
    path: { workspace_id: workspaceId, scope, id },
  }),
  staleTime: 0,
  refetchInterval: 30_000,
})

import { getApiErrorStatus } from "@iivanpopov/kubb/client"
import { error } from "@sveltejs/kit"

import { getApiV1WorkspacesWorkspaceIdDeviceGroupsQueryOptions } from "#api"
import { formatApiError } from "#common/lib/api-error.ts"
import { queryClient } from "#common/lib/query-client.ts"
import { toResult } from "#common/lib/result.ts"

import type { LayoutLoad } from "./$types"

export const load: LayoutLoad = async ({ parent, params }) => {
  await parent()
  const workspaceId = Number(params.workspaceId)
  const result = await toResult(
    queryClient.query(
      getApiV1WorkspacesWorkspaceIdDeviceGroupsQueryOptions({
        path: { workspace_id: workspaceId },
      }),
    ),
  )
  if (!result.ok) {
    error(
      getApiErrorStatus(result.error) ?? 500,
      formatApiError(result.error, "Failed to load device groups."),
    )
  }

  return {
    workspaceId,
    deviceGroups: result.data ?? [],
  }
}

import { resolve } from "$app/paths"
import { getApiErrorStatus } from "@iivanpopov/kubb/client"
import { error, redirect } from "@sveltejs/kit"

import { getApiV1WorkspacesWorkspaceIdDeviceGroupsQueryOptions } from "#api"
import { formatApiError } from "#common/lib/api-error.ts"
import { queryClient } from "#common/lib/query-client.ts"
import { toResult } from "#common/lib/result.ts"

import type { PageLoad } from "./$types"

export const load: PageLoad = async ({ parent }) => {
  const { workspaceId } = await parent()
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

  const deviceGroups = result.data ?? []
  if (deviceGroups.length === 0) return { workspaceId }

  if (matchMedia("(width >= 48rem)").matches) {
    redirect(
      302,
      resolve("/(protected)/[workspaceId]/devices/[groupId]", {
        workspaceId: String(workspaceId),
        groupId: String(deviceGroups[0].id),
      }),
    )
  }

  return { workspaceId }
}

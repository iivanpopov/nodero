import { resolve } from "$app/paths"
import { getApiErrorStatus } from "@iivanpopov/kubb/client"
import { error, redirect } from "@sveltejs/kit"

import {
  getApiV1WorkspacesWorkspaceIdDeviceGroupsGroupIdApiKeysQueryOptions,
  getApiV1WorkspacesWorkspaceIdDeviceGroupsGroupIdDevicesQueryOptions,
  getApiV1WorkspacesWorkspaceIdDeviceGroupsQueryOptions,
} from "#api"
import { formatApiError } from "#common/lib/api-error.ts"
import { queryClient } from "#common/lib/query-client.ts"
import { toResult } from "#common/lib/result.ts"

import type { PageLoad } from "./$types"

export const load: PageLoad = async ({ parent, params }) => {
  const { workspaceId } = await parent()
  const groupsResult = await toResult(
    queryClient.query(
      getApiV1WorkspacesWorkspaceIdDeviceGroupsQueryOptions({
        path: { workspace_id: workspaceId },
      }),
    ),
  )
  if (!groupsResult.ok) {
    error(
      getApiErrorStatus(groupsResult.error) ?? 500,
      formatApiError(groupsResult.error, "Failed to load device groups."),
    )
  }

  const deviceGroups = groupsResult.data ?? []
  if (deviceGroups.length === 0) {
    redirect(
      302,
      resolve("/(protected)/[workspaceId]/devices", { workspaceId: params.workspaceId }),
    )
  }

  const activeGroup = deviceGroups.find((deviceGroup) => String(deviceGroup.id) === params.groupId)
  if (!activeGroup) {
    redirect(
      302,
      resolve("/(protected)/[workspaceId]/devices/[groupId]", {
        workspaceId: params.workspaceId,
        groupId: String(deviceGroups[0].id),
      }),
    )
  }

  const [apiKeysResult, devicesResult] = await Promise.all([
    toResult(
      queryClient.query(
        getApiV1WorkspacesWorkspaceIdDeviceGroupsGroupIdApiKeysQueryOptions({
          path: { workspace_id: workspaceId, group_id: activeGroup.id },
        }),
      ),
    ),
    toResult(
      queryClient.query(
        getApiV1WorkspacesWorkspaceIdDeviceGroupsGroupIdDevicesQueryOptions({
          path: { workspace_id: workspaceId, group_id: activeGroup.id },
        }),
      ),
    ),
  ])

  if (!apiKeysResult.ok) {
    error(
      getApiErrorStatus(apiKeysResult.error) ?? 500,
      formatApiError(apiKeysResult.error, "Failed to load API keys."),
    )
  }
  if (!devicesResult.ok) {
    error(
      getApiErrorStatus(devicesResult.error) ?? 500,
      formatApiError(devicesResult.error, "Failed to load devices."),
    )
  }

  return {
    activeGroup,
    apiKeys: apiKeysResult.data ?? [],
    devices: devicesResult.data ?? [],
  }
}

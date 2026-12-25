import { resolve } from "$app/paths"
import { redirect } from "@sveltejs/kit"

import { getApiV1WorkspacesQueryOptions } from "#api"
import { queryClient } from "#common/lib/query-client.ts"

import type { LayoutLoad } from "./$types"

export const load: LayoutLoad = async ({ params }) => {
  const workspaces = (await queryClient.query(getApiV1WorkspacesQueryOptions())) ?? []
  if (workspaces.length === 0) redirect(302, resolve("/(protected)"))

  const activeWorkspace = workspaces.find(
    (workspace) => String(workspace.id) === params.workspaceId,
  )
  if (!activeWorkspace) {
    redirect(302, resolve("/(protected)/[workspaceId]", { workspaceId: String(workspaces[0].id) }))
  }

  return { activeWorkspace }
}

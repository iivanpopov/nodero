import { resolve } from "$app/paths"
import { redirect } from "@sveltejs/kit"

import type { LayoutLoad } from "./$types"

export const load: LayoutLoad = async ({ params, parent }) => {
  const { workspaces } = await parent()
  if (workspaces.length === 0) redirect(302, resolve("/(protected)"))

  const activeWorkspace = workspaces.find(
    (workspace) => String(workspace.id) === params.workspaceId,
  )
  if (!activeWorkspace) {
    redirect(302, resolve("/(protected)/[workspaceId]", { workspaceId: String(workspaces[0].id) }))
  }

  return { activeWorkspace }
}

import { resolve } from "$app/paths"
import { redirect } from "@sveltejs/kit"

import type { PageLoad } from "./$types"

export const load: PageLoad = async ({ parent }) => {
  const { workspaces } = await parent()
  if (workspaces.length > 0) {
    redirect(302, resolve("/(protected)/[workspaceId]", { workspaceId: String(workspaces[0].id) }))
  }
}

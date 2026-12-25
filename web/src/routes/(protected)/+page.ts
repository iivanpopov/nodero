import { resolve } from "$app/paths"
import { redirect } from "@sveltejs/kit"

import { getApiV1WorkspacesQueryOptions } from "#api"
import { queryClient } from "#common/lib/query-client.ts"

import type { PageLoad } from "./$types"

export const load: PageLoad = async () => {
  const workspaces = (await queryClient.query(getApiV1WorkspacesQueryOptions())) ?? []
  if (workspaces.length > 0) {
    redirect(302, resolve("/(protected)/[workspaceId]", { workspaceId: String(workspaces[0].id) }))
  }
}

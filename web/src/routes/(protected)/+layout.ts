import { resolve } from "$app/paths"
import { getApiErrorStatus } from "@iivanpopov/kubb/client"
import { error, redirect } from "@sveltejs/kit"

import { getApiV1WorkspacesQueryOptions } from "#api"
import { formatApiError } from "#common/lib/api-error.ts"
import { queryClient } from "#common/lib/query-client.ts"
import { toResult } from "#common/lib/result.ts"
import { loadSession } from "#routes/_/lib/session.ts"

import type { LayoutLoad } from "./$types"

export const load: LayoutLoad = async () => {
  const user = await loadSession()
  if (!user) redirect(302, resolve("/auth"))

  const result = await toResult(queryClient.query(getApiV1WorkspacesQueryOptions()))
  if (!result.ok) {
    error(
      getApiErrorStatus(result.error) ?? 500,
      formatApiError(result.error, "Failed to load workspaces."),
    )
  }

  return { user }
}

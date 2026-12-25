import { resolve } from "$app/paths"
import { getApiErrorStatus } from "@iivanpopov/kubb/client"
import { error, redirect } from "@sveltejs/kit"

import { getApiV1Workspaces } from "#api"
import { formatApiError } from "#common/lib/api-error.ts"
import { toResult } from "#common/lib/result.ts"
import { WORKSPACES_DEPENDENCY } from "#routes/(protected)/_/constants/workspaces.ts"
import { loadSession } from "#routes/_/lib/session.ts"

import type { LayoutLoad } from "./$types"

export const load: LayoutLoad = async ({ depends }) => {
  depends(WORKSPACES_DEPENDENCY)
  const user = await loadSession()
  if (!user) redirect(302, resolve("/auth"))

  const result = await toResult(getApiV1Workspaces())
  if (!result.ok) {
    error(
      getApiErrorStatus(result.error) ?? 500,
      formatApiError(result.error, "Failed to load workspaces."),
    )
  }

  return { user, workspaces: result.data ?? [] }
}

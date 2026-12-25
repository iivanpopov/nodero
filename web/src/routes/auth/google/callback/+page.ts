import { getApiErrorMessage, isApiError } from "@iivanpopov/kubb/client"
import { error, redirect } from "@sveltejs/kit"

import { getApiV1AuthGoogleCallback } from "#api"
import { LOCALSTORAGE_SESSION_TOKEN } from "#routes/_/constants/session.ts"

import type { PageLoad } from "./$types"

export const load: PageLoad = async ({ url }) => {
  const code = url.searchParams.get("code") ?? undefined

  const res = await getApiV1AuthGoogleCallback({ query: { code }, throwOnError: false })

  if (res.error !== undefined || !res.data?.token) {
    const data = isApiError(res.error)
      ? (res.error.data as { detail?: unknown } | undefined)
      : undefined
    const detail =
      typeof data?.detail === "string" && data.detail.length > 0 ? data.detail : undefined
    error(res.status ?? 500, detail ?? getApiErrorMessage(res.error, "unknown error"))
  }

  localStorage.setItem(LOCALSTORAGE_SESSION_TOKEN, res.data.token)

  redirect(302, "/")
}

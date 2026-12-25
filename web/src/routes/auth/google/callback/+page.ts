import { resolve } from "$app/paths"
import { error, redirect } from "@sveltejs/kit"

import { getApiV1AuthGoogleCallback } from "#api"
import { formatApiError } from "#common/lib/api-error.ts"
import { LOCALSTORAGE_SESSION_TOKEN } from "#routes/_/constants/session.ts"

import type { PageLoad } from "./$types"

export const load: PageLoad = async ({ url }) => {
  const code = url.searchParams.get("code") ?? undefined

  const res = await getApiV1AuthGoogleCallback({ query: { code }, throwOnError: false })

  if (res.error !== undefined || !res.data?.token) {
    error(res.status ?? 500, formatApiError(res.error, "unknown error"))
  }

  localStorage.setItem(LOCALSTORAGE_SESSION_TOKEN, res.data.token)

  redirect(302, resolve("/(protected)"))
}

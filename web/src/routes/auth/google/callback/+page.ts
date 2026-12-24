import { error, redirect } from "@sveltejs/kit"

import { getApiV1AuthGoogleCallback } from "#api"
import { LOCALSTORAGE_SESSION_TOKEN } from "#routes/_/constants/session.ts"

import type { PageLoad } from "./$types"

export const load: PageLoad = async ({ url }) => {
  const code = url.searchParams.get("code") ?? undefined

  const res = await getApiV1AuthGoogleCallback({ query: { code }, throwOnError: false })

  if (!res.response.ok || !res.data?.token) {
    const detail = res.error && "detail" in res.error ? res.error.detail : undefined
    error(res.status, detail ?? "unknown error")
  }

  localStorage.setItem(LOCALSTORAGE_SESSION_TOKEN, res.data.token)

  redirect(302, "/")
}

import { redirect } from "@sveltejs/kit"

import { getApiV1AuthMe } from "#api"
import { LOCALSTORAGE_SESSION_TOKEN } from "#routes/_/constants/session.ts"

import type { PageLoad } from "./$types"

export const load: PageLoad = async () => {
  const token = localStorage.getItem(LOCALSTORAGE_SESSION_TOKEN)
  if (!token) return

  const session = await getApiV1AuthMe({ throwOnError: false })
  if (session.error === undefined && session.data) redirect(302, "/")

  localStorage.removeItem(LOCALSTORAGE_SESSION_TOKEN)
}

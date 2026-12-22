import { redirect } from "@sveltejs/kit"

import { getApiV1AuthMe } from "#api"
import { LOCALSTORAGE_SESSION_TOKEN } from "#routes/_constants/index.ts"

import type { PageLoad } from "./$types"

export const load: PageLoad = async () => {
  const token = localStorage.getItem(LOCALSTORAGE_SESSION_TOKEN)
  if (!token) return

  const session = await getApiV1AuthMe({ throwOnError: false })
  if (session.response.ok && session.data) redirect(302, "/")

  localStorage.removeItem(LOCALSTORAGE_SESSION_TOKEN)
}

import { resolve } from "$app/paths"
import { redirect } from "@sveltejs/kit"

import { loadSession } from "#routes/_/lib/session.ts"

import type { PageLoad } from "./$types"

export const load: PageLoad = async () => {
  const user = await loadSession()
  if (user) redirect(302, resolve("/(protected)"))
}

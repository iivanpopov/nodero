import { redirect } from '@sveltejs/kit'

import { getApiV1AuthMe } from '#api'
import { LOCALSTORAGE_SESSION_TOKEN } from '#routes/_constants/index.ts'

import type { LayoutLoad } from './$types'

export const load: LayoutLoad = async () => {
  const token = localStorage.getItem(LOCALSTORAGE_SESSION_TOKEN)
  if (!token) redirect(302, '/auth')

  const session = await getApiV1AuthMe({ throwOnError: false })
  if (!session.response.ok || !session.data) {
    localStorage.removeItem(LOCALSTORAGE_SESSION_TOKEN)
    redirect(302, '/auth')
  }

  return { user: session.data }
}

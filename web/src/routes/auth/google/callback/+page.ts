import { error, redirect } from '@sveltejs/kit'

import { getApiV1AuthGoogleCallback } from '#api'
import { LOCALSTORAGE_SESSION_TOKEN } from '#routes/_constants/index.ts'

import type { PageLoad } from './$types'

export const load: PageLoad = async ({ url }) => {
  const code = url.searchParams.get('code') ?? undefined

  const res = await getApiV1AuthGoogleCallback({ query: { code }, throwOnError: false })

  if (!res.response.ok || !res.data?.token)
    error(res.status, (res.error as any)?.detail ?? 'unknown error')

  localStorage.setItem(LOCALSTORAGE_SESSION_TOKEN, res.data.token)

  redirect(302, '/')
}

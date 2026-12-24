import type { ClientInit } from "@sveltejs/kit/hooks"

import { client } from "#api"
import { LOCALSTORAGE_SESSION_TOKEN } from "#routes/_/constants/session.ts"

export const init: ClientInit = async () => {
  if (import.meta.env.PROD) client.setConfig({ baseURL: import.meta.env.VITE_BACKEND_URL })

  client.interceptors.request.use((request) => {
    const sessionToken = localStorage.getItem(LOCALSTORAGE_SESSION_TOKEN)
    if (!sessionToken) return request

    request.headers["Authorization"] = `Bearer ${sessionToken}`
    return request
  })
}

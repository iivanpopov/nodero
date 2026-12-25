import type { ClientInit } from "@sveltejs/kit/hooks"
import { configureClient } from "@iivanpopov/kubb/client"

import { LOCALSTORAGE_SESSION_TOKEN } from "#routes/_/constants/session.ts"

export const init: ClientInit = async () => {
  configureClient({
    ...(import.meta.env.PROD ? { baseURL: import.meta.env.VITE_BACKEND_URL } : {}),
    onRequest({ options }) {
      const sessionToken = localStorage.getItem(LOCALSTORAGE_SESSION_TOKEN)
      if (!sessionToken) return

      const headers = new Headers(options.headers)
      headers.set("Authorization", `Bearer ${sessionToken}`)
      options.headers = headers
    },
  })
}

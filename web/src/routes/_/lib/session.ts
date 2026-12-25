import type { GetCurrentUserBody } from "#api"
import { getApiV1AuthMe, postApiV1AuthLogout } from "#api"
import { LOCALSTORAGE_SESSION_TOKEN } from "#routes/_/constants/session.ts"

export const loadSession = async (): Promise<GetCurrentUserBody | undefined> => {
  const token = localStorage.getItem(LOCALSTORAGE_SESSION_TOKEN)
  if (!token) return

  const session = await getApiV1AuthMe({ throwOnError: false })
  if (session.error !== undefined || !session.data) {
    localStorage.removeItem(LOCALSTORAGE_SESSION_TOKEN)
    return
  }

  return session.data
}

export const logout = async () => {
  try {
    await postApiV1AuthLogout({ throwOnError: false })
  } finally {
    localStorage.removeItem(LOCALSTORAGE_SESSION_TOKEN)
  }
}

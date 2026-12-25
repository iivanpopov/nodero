import { getApiErrorMessage, isApiError } from "@iivanpopov/kubb/client"

export const formatApiError = (error: unknown, fallback: string): string => {
  if (!isApiError(error)) return getApiErrorMessage(error, fallback)

  const detail = error.data?.detail
  const message = typeof detail === "string" ? detail : getApiErrorMessage(error, fallback)
  const requestId = error.response?.headers.get("x-request-id")

  return requestId ? `${message} (Request ID: ${requestId})` : message
}

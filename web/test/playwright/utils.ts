import type { Page, Request, Response, Route } from "@playwright/test"
import { isMatch } from "es-toolkit/compat"

const HTTP_METHODS = ["GET", "POST", "PATCH", "PUT", "DELETE"] as const

type RequestMethod = (typeof HTTP_METHODS)[number]

interface GetRouteRegexpOptions {
  exact?: boolean
}

const ESCAPE_REGEXP = /[.*+?^${}()|[\]\\]/g

const getRouteRegexp = (pattern: string, options: GetRouteRegexpOptions = {}): RegExp => {
  const source = pattern
    .replaceAll(ESCAPE_REGEXP, "\\$&")
    .replaceAll(/:[\w.-]+/g, "[^/?#]+")
    .replaceAll("\\*", ".*")

  return new RegExp(`${options.exact ? "^" : ""}${source}$`)
}

type FulfillOptions = NonNullable<Parameters<Route["fulfill"]>[0]>
type RouteOptions = NonNullable<Parameters<Page["route"]>[2]>

interface MockResponseOptions<Body> extends Omit<FulfillOptions, "body" | "json" | "path"> {
  body?: Body
  method?: RequestMethod
  path: RegExp | string
}

export const mockResponse = <Body>(
  page: Page,
  { path, method, body, ...fulfill }: MockResponseOptions<Body>,
  options?: RouteOptions,
) =>
  page.route(
    typeof path === "string" ? getRouteRegexp(path) : path,
    (route) => {
      if (method && route.request().method() !== method) return route.fallback()
      return route.fulfill({ ...fulfill, json: body })
    },
    options,
  )

interface TrackRequestsOptions {
  exact?: boolean
  methods?: RequestMethod[]
  path: RegExp | string
}

export const trackRequests = (
  page: Page,
  { path, methods = [...HTTP_METHODS], exact }: TrackRequestsOptions,
): Request[] => {
  const matcher = typeof path === "string" ? getRouteRegexp(path, { exact }) : path

  const sentRequests: Request[] = []
  page.on("request", (request) => {
    if (!methods.includes(request.method() as RequestMethod)) return
    if (matcher.test(request.url())) sentRequests.push(request)
  })

  return sentRequests
}

type WaitForRequestOptions = NonNullable<Parameters<Page["waitForRequest"]>[1]>

interface WaitRequestOptions<Body> {
  body?: Body
  exact?: boolean
  method?: RequestMethod
  path: RegExp | string
}

export const waitRequest = <Body>(
  page: Page,
  { path, method, body, exact }: WaitRequestOptions<Body>,
  options?: WaitForRequestOptions,
): Promise<Request> => {
  const matcher = typeof path === "string" ? getRouteRegexp(path, { exact }) : path

  return page.waitForRequest((request) => {
    if (!matcher.test(request.url())) return false
    if (method !== undefined && request.method() !== method) return false

    if (body !== undefined && body !== null) {
      try {
        if (!isMatch(request.postDataJSON(), body)) return false
      } catch {
        return false
      }
    }

    return true
  }, options)
}

type WaitForResponseOptions = NonNullable<Parameters<Page["waitForResponse"]>[1]>

interface WaitResponseOptions {
  exact?: boolean
  method?: RequestMethod
  path: RegExp | string
  status?: number
}

export const waitResponse = (
  page: Page,
  { path, status, method, exact }: WaitResponseOptions,
  options?: WaitForResponseOptions,
): Promise<Response> => {
  const matcher = typeof path === "string" ? getRouteRegexp(path, { exact }) : path

  return page.waitForResponse((response) => {
    if (!matcher.test(response.url())) return false
    if (status !== undefined && response.status() !== status) return false
    if (method !== undefined && response.request().method() !== method) return false

    return true
  }, options)
}

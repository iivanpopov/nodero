import type { Page } from "@playwright/test"

import type { GetCurrentUserBody, WorkspaceDTO } from "../../generated/api/types"
import { mockResponse } from "./utils"

// WHY: The API serializes int64 IDs as JSON numbers.
export type Workspace = Omit<WorkspaceDTO, "id"> & { id: number }

export const WORKSPACES_PATH = "/api/v1/workspaces"
const SESSION_PATH = "/api/v1/auth/me"
const SESSION_TOKEN_KEY = "nodero_session_token"
const SESSION_USER = {
  id: 1,
  email: "user@example.org",
  created_at: "2026-01-01T00:00:00Z",
} satisfies Omit<GetCurrentUserBody, "id"> & { id: number }

export const mockSession = async (page: Page) => {
  await page.addInitScript((key) => localStorage.setItem(key, "test-session"), SESSION_TOKEN_KEY)
  await page.route("**/api/v1/**", (route) => route.abort())
  await mockResponse(page, { path: SESSION_PATH, method: "GET", body: SESSION_USER })
}

export const mockWorkspaces = (page: Page, workspaces: Workspace[]) =>
  mockResponse(page, {
    path: WORKSPACES_PATH,
    method: "GET",
    body: workspaces.length > 0 ? workspaces : null,
  })

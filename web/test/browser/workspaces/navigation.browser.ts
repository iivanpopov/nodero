import { expect, test } from "@playwright/test"

import { mockSession, mockWorkspaces, WORKSPACES_PATH } from "../../playwright/session"
import { mockResponse, trackRequests, waitResponse } from "../../playwright/utils"
import {
  CREATE_BUTTON_NAME,
  DESIGN,
  DESIGN_SETTINGS_URL,
  DESIGN_URL,
  ENGINEERING,
  ENGINEERING_SETTINGS_URL,
  HOME_URL,
  LOAD_ERROR,
  MOBILE_VIEWPORT,
  NAME_LABEL,
  NAVIGATION_DIALOG_NAME,
  OPEN_MENU_BUTTON_NAME,
  REDIRECT_ENTRY_URLS,
  SAVE_BUTTON_NAME,
  SETTINGS_LINK_NAME,
  SWITCH_BUTTON_NAME,
} from "./constants"

test.beforeEach(async ({ page }) => {
  await mockSession(page)
})

test("Should open the workspace directly with one list request", async ({ page }) => {
  await mockWorkspaces(page, [DESIGN])
  const requests = trackRequests(page, { path: WORKSPACES_PATH, methods: ["GET"] })

  await page.goto(DESIGN_URL)

  await expect(page).toHaveURL(DESIGN_URL)
  await expect(page.getByRole("link", { name: DESIGN.name })).toBeVisible()
  expect(requests).toHaveLength(1)
})

REDIRECT_ENTRY_URLS.forEach((url) => {
  test(`Should redirect ${url} to the first workspace`, async ({ page }) => {
    await mockWorkspaces(page, [DESIGN])

    await page.goto(url)

    await expect(page).toHaveURL(DESIGN_URL)
    await expect(page.getByRole("link", { name: DESIGN.name })).toBeVisible()
  })
})

test("Should redirect a workspace URL to home for an empty account", async ({ page }) => {
  await mockWorkspaces(page, [])

  await page.goto(DESIGN_URL)

  await expect(page).toHaveURL(HOME_URL)
  await expect(page.getByRole("button", { name: CREATE_BUTTON_NAME })).toBeVisible()
})

test("Should keep settings open and replace the draft when switching workspaces", async ({
  page,
}) => {
  await mockWorkspaces(page, [DESIGN, ENGINEERING])
  const requests = trackRequests(page, { path: WORKSPACES_PATH, methods: ["GET"] })
  await page.goto(DESIGN_URL)
  await page.getByRole("link", { name: SETTINGS_LINK_NAME }).click()

  const name = page.getByRole("textbox", { name: NAME_LABEL })
  await expect(name).toHaveValue(DESIGN.name)
  await name.fill("Unsaved")
  await page.getByRole("button", { name: SWITCH_BUTTON_NAME }).click()
  await page.getByRole("option", { name: ENGINEERING.name }).click()

  await expect(page).toHaveURL(ENGINEERING_SETTINGS_URL)
  await expect(name).toHaveValue(ENGINEERING.name)
  await expect(page.getByRole("button", { name: SAVE_BUTTON_NAME })).toBeDisabled()
  expect(requests).toHaveLength(1)
})

test.describe("Mobile navigation", () => {
  test.use({ viewport: MOBILE_VIEWPORT, hasTouch: true })

  test("Should close the drawer when opening workspace settings", async ({ page }) => {
    await mockWorkspaces(page, [DESIGN])
    await page.goto(DESIGN_URL)

    const trigger = page.getByRole("button", { name: OPEN_MENU_BUTTON_NAME })
    await trigger.tap()
    await expect(trigger).toHaveAttribute("aria-expanded", "true")
    const drawer = page.getByRole("dialog", { name: NAVIGATION_DIALOG_NAME })
    await drawer.getByRole("link", { name: SETTINGS_LINK_NAME }).tap()

    await expect(page).toHaveURL(DESIGN_SETTINGS_URL)
    await expect(drawer).toBeHidden()
    await expect(page.getByRole("textbox", { name: NAME_LABEL })).toHaveValue(DESIGN.name)
  })
})

test("Should show the status and request ID when loading workspaces fails", async ({ page }) => {
  const failure = { path: WORKSPACES_PATH, method: "GET", status: 503 } as const
  await mockResponse(page, {
    ...failure,
    headers: { "x-request-id": "test-456" },
    body: { detail: "List failed" },
  })

  await Promise.all([waitResponse(page, failure), page.goto(DESIGN_URL)])

  await expect(page.getByRole("heading")).toHaveText(LOAD_ERROR)
})

import type { Page } from "@playwright/test"
import { expect, test } from "@playwright/test"

import type { Workspace } from "../../playwright/session"
import { mockSession, mockWorkspaces, WORKSPACES_PATH } from "../../playwright/session"
import { mockResponse, trackRequests, waitRequest, waitResponse } from "../../playwright/utils"
import {
  CONFIRM_DELETE_BUTTON_NAME,
  CONFIRM_CREATE_BUTTON_NAME,
  CREATE_BUTTON_NAME,
  DELETE_BUTTON_NAME,
  DESIGN,
  DESIGN_SETTINGS_URL,
  DESIGN_URL,
  ENGINEERING,
  ENGINEERING_URL,
  HOME_URL,
  NAME_LABEL,
  RENAMED_DESIGN,
  RENAME_ERROR,
  SAVE_BUTTON_NAME,
  SWITCH_BUTTON_NAME,
  TAKEN_NAME,
} from "./constants"

const DESIGN_PATH = `${WORKSPACES_PATH}/${DESIGN.id}`
const CREATE = { path: WORKSPACES_PATH, method: "POST", status: 201 } as const
const RENAME = { path: DESIGN_PATH, method: "PATCH" } as const
const DELETE = { path: DESIGN_PATH, method: "DELETE", status: 204 } as const

test.beforeEach(async ({ page }) => {
  await mockSession(page)
})

test("Should open the newly created workspace from the switcher", async ({ page }) => {
  await mockWorkspaces(page, [DESIGN])
  const requests = trackRequests(page, { path: WORKSPACES_PATH, methods: ["GET"] })
  await page.goto(DESIGN_URL)
  await page.getByRole("button", { name: SWITCH_BUTTON_NAME }).click()
  await page.getByRole("button", { name: CREATE_BUTTON_NAME }).click()
  const dialog = page.getByRole("dialog", { name: CREATE_BUTTON_NAME })
  await dialog.getByRole("textbox", { name: NAME_LABEL }).fill(ENGINEERING.name)

  await mockResponse(page, { ...CREATE, body: ENGINEERING })
  await mockWorkspaces(page, [DESIGN, ENGINEERING])
  await Promise.all([
    waitRequest(page, { ...CREATE, body: { name: ENGINEERING.name } }),
    waitResponse(page, CREATE),
    dialog.getByRole("button", { name: CONFIRM_CREATE_BUTTON_NAME }).click(),
  ])

  await expect(page).toHaveURL(ENGINEERING_URL)
  await expect(page.getByRole("link", { name: ENGINEERING.name })).toBeVisible()
  await expect(dialog).toBeHidden()
  expect(requests).toHaveLength(2)
})

test("Should open empty home for an empty account and create the first workspace", async ({
  page,
}) => {
  await mockWorkspaces(page, [])
  await page.goto(HOME_URL)
  await expect(page).toHaveURL(HOME_URL)

  await page.getByRole("button", { name: CREATE_BUTTON_NAME }).click()
  const dialog = page.getByRole("dialog", { name: CREATE_BUTTON_NAME })
  await dialog.getByRole("textbox", { name: NAME_LABEL }).fill(DESIGN.name)
  await mockResponse(page, { ...CREATE, body: DESIGN })
  await mockWorkspaces(page, [DESIGN])
  await Promise.all([
    waitRequest(page, { ...CREATE, body: { name: DESIGN.name } }),
    waitResponse(page, CREATE),
    dialog.getByRole("button", { name: CONFIRM_CREATE_BUTTON_NAME }).click(),
  ])

  await expect(page).toHaveURL(DESIGN_URL)
  await expect(page.getByRole("link", { name: DESIGN.name })).toBeVisible()
  await expect(dialog).toBeHidden()
})

test("Should show a rename failure and update the switcher after retry", async ({ page }) => {
  await mockWorkspaces(page, [DESIGN])
  await mockResponse(page, {
    ...RENAME,
    status: 409,
    headers: { "x-request-id": "test-123" },
    body: { detail: "Already taken" },
  })
  await page.goto(DESIGN_SETTINGS_URL)

  const name = page.getByRole("textbox", { name: NAME_LABEL })
  const save = page.getByRole("button", { name: SAVE_BUTTON_NAME })
  await name.fill(TAKEN_NAME)
  await Promise.all([
    waitRequest(page, { ...RENAME, body: { name: TAKEN_NAME } }),
    waitResponse(page, { ...RENAME, status: 409 }),
    save.click(),
  ])
  await expect(page.getByRole("status")).toHaveText(RENAME_ERROR)
  await expect(name).toHaveValue(TAKEN_NAME)

  await mockResponse(page, { ...RENAME, body: RENAMED_DESIGN })
  await mockWorkspaces(page, [RENAMED_DESIGN])
  await name.fill(RENAMED_DESIGN.name)
  await Promise.all([
    waitRequest(page, { ...RENAME, body: { name: RENAMED_DESIGN.name } }),
    waitResponse(page, { ...RENAME, status: 200 }),
    save.click(),
  ])

  await expect(page.getByRole("link", { name: RENAMED_DESIGN.name })).toBeVisible()
  await expect(save).toBeDisabled()
})

const deleteDesignWorkspace = async (page: Page, remaining: Workspace[]) => {
  await mockWorkspaces(page, [DESIGN, ...remaining])
  await mockResponse(page, DELETE)
  await page.goto(DESIGN_SETTINGS_URL)
  await page.getByRole("button", { name: DELETE_BUTTON_NAME }).click()
  await mockWorkspaces(page, remaining)
  await Promise.all([
    waitResponse(page, DELETE),
    page.getByRole("alertdialog").getByRole("button", { name: CONFIRM_DELETE_BUTTON_NAME }).click(),
  ])
}

test("Should switch to the remaining workspace and remove the deleted choice", async ({ page }) => {
  await deleteDesignWorkspace(page, [ENGINEERING])

  await expect(page).toHaveURL(ENGINEERING_URL)
  await expect(page.getByRole("link", { name: ENGINEERING.name })).toBeVisible()
  await page.getByRole("button", { name: SWITCH_BUTTON_NAME }).click()
  await expect(page.getByRole("option")).toHaveText([ENGINEERING.name])
})

test("Should open empty home after deleting the last workspace", async ({ page }) => {
  await deleteDesignWorkspace(page, [])

  await expect(page).toHaveURL(HOME_URL)
  await expect(page.getByRole("button", { name: CREATE_BUTTON_NAME })).toBeVisible()
})

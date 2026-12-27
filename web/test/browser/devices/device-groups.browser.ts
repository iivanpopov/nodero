import { expect, test } from "@playwright/test"

import { mockSession, mockWorkspaces } from "../../playwright/session"
import { mockResponse, waitRequest, waitResponse } from "../../playwright/utils"
import { DESIGN } from "../workspaces/constants"

const GROUPS_PATH = `/api/v1/workspaces/${DESIGN.id}/device-groups`
const HOME_LAB = {
  id: 10,
  workspace_id: DESIGN.id,
  name: "Home lab",
  device_count: 0,
  api_key_count: 0,
  created_at: "2026-12-26T10:00:00Z",
}
const HOME_LAB_WITH_KEY = { ...HOME_LAB, api_key_count: 1 }
const RENAMED_GROUP = { ...HOME_LAB_WITH_KEY, name: "Office lab" }
const OFFICE_GROUP = {
  id: 11,
  workspace_id: DESIGN.id,
  name: "Office",
  device_count: 0,
  api_key_count: 0,
  created_at: "2026-12-26T11:00:00Z",
}
const KEYS_PATH = `${GROUPS_PATH}/${HOME_LAB.id}/api-keys`
const DEVICES_PATH = `${GROUPS_PATH}/${HOME_LAB.id}/devices`
const DEVICE_UUID = "550e8400-e29b-41d4-a716-446655440000"
const DEVICE = {
  id: 201,
  device_group_id: HOME_LAB.id,
  device_id: DEVICE_UUID,
  note: "",
  status: "online",
  last_heartbeat_at: "2026-12-27T18:00:00Z",
  created_at: "2026-12-26T12:00:00Z",
}
const DEVICE_WITH_NOTE = { ...DEVICE, note: "Lab PC #1" }
const RAW_API_KEY = "ndr_0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
const API_KEY = {
  id: 101,
  device_group_id: HOME_LAB.id,
  key_prefix: RAW_API_KEY.slice(0, 12),
  note: "Main router master",
  created_at: "2026-12-26T12:00:00Z",
}
const DEVICES_URL = `/${DESIGN.id}/devices`
const HOME_LAB_URL = `${DEVICES_URL}/${HOME_LAB.id}`
const OFFICE_URL = `${DEVICES_URL}/${OFFICE_GROUP.id}`

test.beforeEach(async ({ page, context }) => {
  await context.grantPermissions(["clipboard-read", "clipboard-write"])
  await mockSession(page)
  await mockWorkspaces(page, [DESIGN])
})

test("Should show empty state with no groups and create the first device group", async ({
  page,
}) => {
  await mockResponse(page, { path: GROUPS_PATH, method: "GET", body: [] })
  await page.goto(DEVICES_URL)

  await expect(page.getByRole("heading", { name: "No device groups" })).toBeVisible()
  await page.getByRole("button", { name: "New group" }).click()

  const dialog = page.getByRole("dialog", { name: "Create device group" })
  await dialog.getByRole("textbox", { name: "Name" }).fill(HOME_LAB.name)

  await mockResponse(page, { path: GROUPS_PATH, method: "POST", status: 201, body: HOME_LAB })
  await mockResponse(page, { path: GROUPS_PATH, method: "GET", body: [HOME_LAB] })
  await mockResponse(page, { path: KEYS_PATH, method: "GET", body: [] })
  await mockResponse(page, { path: DEVICES_PATH, method: "GET", body: [] })

  await Promise.all([
    waitRequest(page, { path: GROUPS_PATH, method: "POST", body: { name: HOME_LAB.name } }),
    waitResponse(page, { path: GROUPS_PATH, method: "POST", status: 201 }),
    dialog.getByRole("button", { name: "Create" }).click(),
  ])

  await expect(page).toHaveURL(HOME_LAB_URL)
  await expect(page.getByRole("navigation", { name: "Device group list" })).toBeVisible()
  await expect(page.getByRole("heading", { name: HOME_LAB.name })).toBeVisible()
  await expect(page.getByText("No API keys yet.")).toBeVisible()
})

test("Should redirect to first group on desktop, create and copy API key once, then revoke it", async ({
  page,
}) => {
  await mockResponse(page, { path: GROUPS_PATH, method: "GET", body: [HOME_LAB] })
  await mockResponse(page, { path: KEYS_PATH, method: "GET", body: [] })
  await mockResponse(page, { path: DEVICES_PATH, method: "GET", body: [] })

  await page.goto(DEVICES_URL)
  await expect(page).toHaveURL(HOME_LAB_URL)

  await page.getByRole("button", { name: "Create API key" }).click()
  const dialog = page.getByRole("dialog", { name: "Create API key" })
  await dialog.getByRole("textbox", { name: "Note (optional)" }).fill(API_KEY.note)

  await mockResponse(page, {
    path: KEYS_PATH,
    method: "POST",
    status: 201,
    body: { ...API_KEY, api_key: RAW_API_KEY },
  })
  await mockResponse(page, { path: GROUPS_PATH, method: "GET", body: [HOME_LAB_WITH_KEY] })
  await mockResponse(page, { path: KEYS_PATH, method: "GET", body: [API_KEY] })

  await Promise.all([
    waitRequest(page, { path: KEYS_PATH, method: "POST", body: { note: API_KEY.note } }),
    waitResponse(page, { path: KEYS_PATH, method: "POST", status: 201 }),
    dialog.getByRole("button", { name: "Create" }).click(),
  ])

  const revealDialog = page.getByRole("dialog", { name: "API key created" })
  await expect(revealDialog.getByText(RAW_API_KEY)).toBeVisible()
  await revealDialog.getByRole("button", { name: "Copy API key" }).click()
  await expect(revealDialog.getByRole("status")).toContainText("Copied")
  await expect.poll(() => page.evaluate(() => navigator.clipboard.readText())).toBe(RAW_API_KEY)

  await revealDialog.getByRole("button", { name: "Done" }).click()
  await expect(revealDialog).toBeHidden()

  const table = page.getByRole("region", { name: "API keys" })
  await expect(
    table.getByRole("cell", { name: `${API_KEY.key_prefix}…`, exact: true }),
  ).toBeVisible()
  await expect(table.getByText(API_KEY.note)).toBeVisible()

  await mockResponse(page, {
    path: `${KEYS_PATH}/${API_KEY.id}`,
    method: "DELETE",
    status: 204,
  })
  await mockResponse(page, { path: GROUPS_PATH, method: "GET", body: [HOME_LAB] })
  await mockResponse(page, { path: KEYS_PATH, method: "GET", body: [] })

  await table.getByRole("button", { name: "Revoke" }).click()
  await Promise.all([
    waitResponse(page, { path: `${KEYS_PATH}/${API_KEY.id}`, method: "DELETE", status: 204 }),
    page.getByRole("alertdialog").getByRole("button", { name: "Revoke" }).click(),
  ])

  await expect(page.getByText("No API keys yet.")).toBeVisible()
})

test("Should rename and delete a device group via the actions menu", async ({ page }) => {
  const groupPath = `${GROUPS_PATH}/${HOME_LAB.id}`
  await mockResponse(page, {
    path: GROUPS_PATH,
    method: "GET",
    body: [HOME_LAB_WITH_KEY, OFFICE_GROUP],
  })
  await mockResponse(page, { path: KEYS_PATH, method: "GET", body: [API_KEY] })
  await mockResponse(page, { path: DEVICES_PATH, method: "GET", body: [] })
  await mockResponse(page, {
    path: `${GROUPS_PATH}/${OFFICE_GROUP.id}/api-keys`,
    method: "GET",
    body: [],
  })
  await mockResponse(page, {
    path: `${GROUPS_PATH}/${OFFICE_GROUP.id}/devices`,
    method: "GET",
    body: [],
  })

  await page.goto(HOME_LAB_URL)
  await page.getByRole("button", { name: "Device group actions" }).click()
  await page.getByRole("menuitem", { name: "Rename group" }).click()

  const renameDialog = page.getByRole("dialog", { name: "Rename device group" })
  await renameDialog.getByRole("textbox", { name: "Name" }).fill(RENAMED_GROUP.name)
  await mockResponse(page, { path: groupPath, method: "PATCH", body: RENAMED_GROUP })
  await mockResponse(page, {
    path: GROUPS_PATH,
    method: "GET",
    body: [RENAMED_GROUP, OFFICE_GROUP],
  })

  await Promise.all([
    waitRequest(page, { path: groupPath, method: "PATCH", body: { name: RENAMED_GROUP.name } }),
    waitResponse(page, { path: groupPath, method: "PATCH", status: 200 }),
    renameDialog.getByRole("button", { name: "Save" }).click(),
  ])

  await expect(page.getByRole("heading", { name: RENAMED_GROUP.name })).toBeVisible()

  await page.getByRole("button", { name: "Device group actions" }).click()
  await page.getByRole("menuitem", { name: "Delete group" }).click()

  await mockResponse(page, { path: groupPath, method: "DELETE", status: 204 })
  await mockResponse(page, { path: GROUPS_PATH, method: "GET", body: [OFFICE_GROUP] })

  await Promise.all([
    waitResponse(page, { path: groupPath, method: "DELETE", status: 204 }),
    page.getByRole("alertdialog").getByRole("button", { name: "Delete" }).click(),
  ])

  await expect(page).toHaveURL(OFFICE_URL)
  await expect(page.getByRole("heading", { name: OFFICE_GROUP.name })).toBeVisible()
  await expect(
    page.getByRole("navigation", { name: "Device group list" }).getByText(RENAMED_GROUP.name),
  ).toBeHidden()
})

test("Should list devices, edit note in the detail panel, and delete a device", async ({
  page,
}) => {
  const devicePath = `${DEVICES_PATH}/${DEVICE.id}`
  await mockResponse(page, { path: GROUPS_PATH, method: "GET", body: [HOME_LAB] })
  await mockResponse(page, { path: KEYS_PATH, method: "GET", body: [] })
  await mockResponse(page, { path: DEVICES_PATH, method: "GET", body: [DEVICE] })

  await page.goto(HOME_LAB_URL)

  const table = page.getByRole("region", { name: "Devices" })
  await expect(table.getByText("Online")).toBeVisible()
  await expect(table.getByText(DEVICE_UUID.slice(0, 8))).toBeVisible()

  await table.getByRole("button", { name: "Unnamed device" }).click()
  const panel = page.getByRole("complementary", { name: "Device details" })
  await expect(panel.getByRole("heading", { name: "Unnamed device" })).toBeVisible()
  await expect(panel.getByText(DEVICE_UUID)).toBeVisible()

  await mockResponse(page, { path: devicePath, method: "PATCH", body: DEVICE_WITH_NOTE })
  await mockResponse(page, { path: DEVICES_PATH, method: "GET", body: [DEVICE_WITH_NOTE] })

  await Promise.all([
    waitRequest(page, { path: devicePath, method: "PATCH", body: { note: DEVICE_WITH_NOTE.note } }),
    waitResponse(page, { path: devicePath, method: "PATCH", status: 200 }),
    panel.getByRole("textbox", { name: "Note" }).fill(DEVICE_WITH_NOTE.note),
  ])

  await expect(table.getByRole("button", { name: DEVICE_WITH_NOTE.note })).toBeVisible()
  await expect(panel.getByRole("heading", { name: DEVICE_WITH_NOTE.note })).toBeVisible()

  await mockResponse(page, { path: devicePath, method: "DELETE", status: 204 })
  await mockResponse(page, { path: DEVICES_PATH, method: "GET", body: [] })

  await panel.getByRole("button", { name: "Delete device" }).click()
  await Promise.all([
    waitResponse(page, { path: devicePath, method: "DELETE", status: 204 }),
    page.getByRole("alertdialog").getByRole("button", { name: "Delete" }).click(),
  ])

  await expect(page.getByText("No devices connected yet.")).toBeVisible()
})

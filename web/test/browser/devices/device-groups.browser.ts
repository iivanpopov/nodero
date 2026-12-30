import { expect, test } from "@playwright/test"

import { mockSession, mockWorkspaces } from "../../playwright/session"
import { mockResponse, trackRequests, waitRequest, waitResponse } from "../../playwright/utils"
import { DESIGN, MOBILE_VIEWPORT, SWITCH_BUTTON_NAME } from "../workspaces/constants"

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
  await mockResponse(page, {
    path: `/api/v1/workspaces/${DESIGN.id}/policies/device/${DEVICE.id}`,
    method: "GET",
    body: { groups: [], rules: [], compiled_count: 0 },
  })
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

  await expect(
    table.getByRole("button", { name: DEVICE_WITH_NOTE.note, exact: true }),
  ).toBeVisible()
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

test.describe("Group rules", () => {
  test.beforeEach(async ({ page }) => {
    await mockResponse(page, { path: GROUPS_PATH, body: [HOME_LAB] })
    await mockResponse(page, { path: KEYS_PATH, body: [] })
    await mockResponse(page, { path: DEVICES_PATH, body: [] })
    await mockResponse(page, { path: "/api/v1/workspaces/1/schedules", body: [] })
    await mockResponse(page, {
      path: "/api/v1/workspaces/1/policies/device-group/10",
      body: { groups: [], rules: [] },
    })
    await page.goto(HOME_LAB_URL)
  })

  test("Should preserve a shared scheduled rule and reset nested settings only after confirmation", async ({
    page,
  }) => {
    const path = "/api/v1/workspaces/1/policies/device-group/10"
    const groupPath = "/api/v1/workspaces/1/policies/device-group/10/rule-group/1"
    const resetPath = `${path}/rule-groups/1/descendants`
    const assigned = {
      assigned: true,
      inherited_on: false,
      binding: { override: "on" },
      reason: "Active",
    }
    const groups = [1, 2].map((id) => ({
      group: { id, name: `Group ${id}`, is_active: true },
      state: assigned,
    }))
    const rules = [1, 2].map((group_id) => ({
      group_id,
      rule: {
        id: 7,
        name: "Chrome",
        is_active: true,
        condition: { path: { pattern: "chrome.exe" } },
        collection: "exe",
        action: "deny",
      },
      state: {
        ...assigned,
        inherited_on: true,
        reason: "Off: schedule",
        schedule_id: 4,
        binding: { override: "on", schedule_id: 4 },
      },
    }))
    await mockResponse(page, { path, method: "GET", body: { groups, rules } })
    await mockResponse(page, { path: groupPath, method: "PUT", status: 204 })
    await mockResponse(page, { path: resetPath, method: "DELETE", status: 204 })
    const writes = trackRequests(page, { path: /\/policies\//, methods: ["PUT", "DELETE"] })
    await page.getByRole("button", { name: "Manage rules" }).click()
    await expect(
      page.getByRole("checkbox", { name: "Chrome, assigned, Off: schedule" }),
    ).toHaveCount(2)
    await expect(page.getByText("Off: schedule", { exact: true })).toHaveCount(2)
    await Promise.all([
      waitResponse(page, { path, method: "GET" }),
      page.getByRole("checkbox", { name: /^Group 1,/ }).click(),
    ])
    expect(writes.map((req) => req.postDataJSON())).toEqual([{ override: "inherit" }])
    expect(writes[0].url()).toContain(groupPath)
    await page.getByRole("button", { name: "Policy for Group 1" }).click()
    await page.getByRole("button", { name: /Reset nested settings/ }).click()
    await expect(page.getByText(/rules shared outside/)).toBeVisible()
    expect(writes).toHaveLength(1)
    await Promise.all([
      waitResponse(page, { path: resetPath, method: "DELETE" }),
      page.getByRole("button", { name: "Confirm reset" }).click(),
    ])
    expect(writes).toHaveLength(2)
  })

  test("Should turn an inherited subgroup off and restore inheritance on the next click", async ({
    page,
  }) => {
    const path = "/api/v1/workspaces/1/policies/device-group/10"
    const subgroupPutPath = "/api/v1/workspaces/1/policies/device-group/10/rule-group/2"
    const inherited = { override: "inherit" }
    const enabled = { override: "on" }
    const disabled = { override: "off" }
    const state = {
      assigned: true,
      inherited_on: true,
      reason: "Active",
      binding: inherited,
    }
    const policy = (binding: typeof inherited) => ({
      groups: [
        {
          group: { id: 1, name: "Browser", is_active: true },
          state: { ...state, inherited_on: false, binding: enabled },
        },
        {
          group: { id: 2, name: "Chrome", parent_id: 1, is_active: true },
          state: {
            ...state,
            binding,
            assigned: binding.override !== "off",
            reason: binding.override === "off" ? "Off: device group" : "Active",
          },
        },
        { group: { id: 3, name: "Edge", parent_id: 1, is_active: true }, state },
      ],
      rules: [],
    })
    await mockResponse(page, { path, method: "GET", body: policy(inherited) })
    await mockResponse(page, { path: subgroupPutPath, method: "PUT", status: 204 })
    const manage = page.getByRole("button", { name: "Manage rules" })
    await manage.click()
    const chrome = page.getByRole("checkbox", { name: /^Chrome,/ })
    const browser = page.getByRole("checkbox", { name: /^Browser,/ })
    await expect(chrome).toHaveAttribute("data-state", "inherited")

    await mockResponse(page, { path, method: "GET", body: policy(disabled) })
    const [off] = await Promise.all([
      waitRequest(page, { path: subgroupPutPath, method: "PUT" }),
      chrome.click(),
    ])
    expect(off.postDataJSON()).toEqual(disabled)
    await expect(chrome).toBeEnabled()
    await expect(chrome).not.toBeChecked()
    await expect(browser).toHaveAttribute("aria-checked", "mixed")
    await expect(page.getByRole("checkbox", { name: "Edge, inherited" })).toBeChecked()

    await page.getByRole("button", { name: "Done", exact: true }).click()
    await Promise.all([waitResponse(page, { path, method: "GET" }), manage.click()])
    await expect(chrome).toHaveAttribute("data-state", "off")

    await mockResponse(page, { path, method: "GET", body: policy(inherited) })
    const [on] = await Promise.all([
      waitRequest(page, { path: subgroupPutPath, method: "PUT" }),
      chrome.click(),
    ])
    expect(on.postDataJSON()).toEqual(inherited)
    await expect(chrome).toBeEnabled()
    await expect(chrome).toHaveAttribute("data-state", "inherited")
    await expect(browser).toBeChecked()
  })

  test("Should override a single rule on a device group and keep bindings editable on compilation error", async ({
    page,
  }) => {
    const path = "/api/v1/workspaces/1/policies/device-group/10"
    const rulePutPath = "/api/v1/workspaces/1/policies/device-group/10/rule/2"
    const state = {
      assigned: true,
      inherited_on: true,
      reason: "Active",
      binding: { override: "inherit" },
    }
    const group = { id: 1, name: "Browsers", is_active: true }
    const rule = {
      id: 2,
      name: "Chrome",
      is_active: true,
      condition: { path: { pattern: "chrome.exe" } },
      collection: "exe",
      action: "deny",
    }
    await mockResponse(page, {
      path,
      method: "GET",
      body: {
        groups: [
          {
            group,
            state: { ...state, inherited_on: false, binding: { override: "on" } },
          },
        ],
        rules: [{ group_id: 1, rule, state }],
        compiled_count: 0,
        compilation_error: "rule expands to more than 64 rules (limit 64)",
      },
    })
    await mockResponse(page, { path: rulePutPath, method: "PUT", status: 204 })

    await page.getByRole("button", { name: "Manage rules" }).click()
    await expect(page.getByText("rule expands to more than 64 rules (limit 64)")).toBeVisible()
    const chrome = page.getByRole("checkbox", { name: "Chrome, inherited" })
    await expect(chrome).toBeEnabled()
    const [req] = await Promise.all([
      waitRequest(page, { path: rulePutPath, method: "PUT" }),
      chrome.click(),
    ])
    expect(req.postDataJSON()).toEqual({ override: "off" })
  })

  test("Should switch between the popover, menu and combobox with one click each", async ({
    page,
  }) => {
    const manage = page.getByRole("button", { name: "Manage rules" })
    const rules = page.getByText("Group rules", { exact: true })
    const account = page.getByText("Signed in as")
    const workspaces = page.getByRole("listbox", { name: "Workspaces" })

    await manage.click()
    await expect(rules).toBeVisible()
    await page.getByRole("button", { name: "Account menu" }).click()
    await expect(account).toBeVisible()
    await expect(rules).toBeHidden()
    await page.getByRole("button", { name: SWITCH_BUTTON_NAME }).click()
    await expect(workspaces).toBeVisible()
    await expect(account).toBeHidden()
    await manage.click()
    await expect(rules).toBeVisible()
    await expect(workspaces).toBeHidden()
  })

  test.describe("Mobile", () => {
    test.use({ viewport: MOBILE_VIEWPORT, hasTouch: true })

    test("Should keep group rules non-modal and switch to the account menu with one tap", async ({
      page,
    }) => {
      await page.getByRole("button", { name: "Manage rules" }).tap()
      const rules = page.locator(":popover-open").getByText("Group rules", { exact: true })
      await expect(rules).toBeVisible()
      await page.getByRole("button", { name: "Account menu" }).tap()
      await expect(rules).toBeHidden()
      await expect(page.getByText("Signed in as")).toBeVisible()
    })
  })
})

test("Should enable a group and disable an inherited raw rule on a device", async ({ page }) => {
  await mockResponse(page, { path: GROUPS_PATH, body: [HOME_LAB] })
  await mockResponse(page, { path: KEYS_PATH, body: [] })
  await mockResponse(page, { path: DEVICES_PATH, body: [DEVICE] })
  const path = "/api/v1/workspaces/1/policies/device/201"
  const groupPath = "/api/v1/workspaces/1/policies/device-group/10"
  const groupRuleGroupPutPath = "/api/v1/workspaces/1/policies/device-group/10/rule-group/1"
  const deviceRuleGroupPutPath = "/api/v1/workspaces/1/policies/device/201/rule-group/1"
  const deviceRulePutPath = "/api/v1/workspaces/1/policies/device/201/rule/2"
  const state = {
    assigned: true,
    inherited_on: true,
    reason: "Active",
    binding: { override: "inherit" },
  }
  const group = { id: 1, name: "Browsers", is_active: true }
  const rule = {
    id: 2,
    name: "Chrome",
    condition: { path: { pattern: "{{windir}}\\chrome.exe" } },
    collection: "exe",
    action: "deny",
  }
  await mockResponse(page, { path: "/api/v1/workspaces/1/schedules", body: [] })
  await mockResponse(page, {
    path: groupPath,
    method: "GET",
    body: {
      groups: [
        {
          group,
          state: {
            ...state,
            assigned: false,
            inherited_on: false,
            reason: "Not attached",
          },
        },
      ],
      rules: [],
    },
  })
  await mockResponse(page, { path: groupRuleGroupPutPath, method: "PUT", status: 204 })
  await mockResponse(page, {
    path,
    method: "GET",
    body: { groups: [{ group, state }], rules: [{ rule, state, group_id: 1 }] },
  })
  await mockResponse(page, { path: deviceRuleGroupPutPath, method: "PUT", status: 204 })
  await mockResponse(page, { path: deviceRulePutPath, method: "PUT", status: 204 })
  await page.goto(HOME_LAB_URL)
  await page.getByRole("button", { name: "Manage rules", exact: true }).click()
  const groupPopover = page.locator(".policy-popup:popover-open")
  await Promise.all([
    waitRequest(page, {
      path: groupRuleGroupPutPath,
      method: "PUT",
      body: { override: "on" },
    }),
    groupPopover.getByRole("checkbox", { name: "Browsers, off" }).click(),
  ])
  await groupPopover.getByRole("button", { name: "Done", exact: true }).click()
  const devicePolicyButton = page.locator("table").getByRole("button", { name: /Policy for/ })
  await devicePolicyButton.click()
  const devicePopover = page.locator(".policy-popup:popover-open")
  await devicePopover.getByRole("button", { name: "Policy for Browsers" }).click()
  await page.getByRole("button", { name: "How to apply rules" }).click()
  await page.getByRole("option", { name: "Turn off on this device" }).click()
  await expect(page.getByRole("button", { name: "Schedule", exact: true })).toHaveCount(0)
  await Promise.all([
    waitRequest(page, {
      path: deviceRuleGroupPutPath,
      method: "PUT",
      body: { override: "off" },
    }),
    page.getByRole("button", { name: "Apply", exact: true }).click(),
  ])
  await devicePopover.getByRole("button", { name: "Done", exact: true }).click()
  await page.getByRole("button", { name: "Unnamed device" }).click()
  const panel = page.getByRole("complementary", { name: "Device details" })
  await panel.getByText("Chrome", { exact: true }).hover()
  await expect(page.getByRole("tooltip")).toContainText(/windir/)
  const checkbox = panel.getByRole("checkbox", { name: "Chrome, inherited" })
  await expect(checkbox).toHaveAttribute("aria-checked", "true")
  await expect(checkbox).toHaveAttribute("data-state", "inherited")
  await Promise.all([
    waitRequest(page, {
      path: deviceRulePutPath,
      method: "PUT",
      body: { override: "off" },
    }),
    checkbox.click(),
  ])
})

test("Should enable only one rule inside a disabled group and show a mixed parent", async ({
  page,
}) => {
  await mockResponse(page, { path: GROUPS_PATH, body: [HOME_LAB] })
  await mockResponse(page, { path: KEYS_PATH, body: [] })
  await mockResponse(page, { path: DEVICES_PATH, body: [DEVICE] })
  await mockResponse(page, { path: "/api/v1/workspaces/1/schedules", body: [] })
  const path = "/api/v1/workspaces/1/policies/device/201"
  const rulePutPath = "/api/v1/workspaces/1/policies/device/201/rule/2"
  const off = {
    assigned: false,
    inherited_on: false,
    reason: "Off: device",
    binding: { override: "inherit" },
  }
  const groups = [
    {
      group: { id: 1, name: "Browsers", is_active: true },
      state: { ...off, inherited_on: true, binding: { override: "off" } },
    },
  ]
  const rules = ["Chrome", "Edge"].map((name, index) => ({
    group_id: 1,
    rule: {
      id: index + 2,
      name,
      is_active: true,
      condition: { path: { pattern: name } },
      collection: "exe",
      action: "deny",
    },
    state: off,
  }))
  await mockResponse(page, { path, method: "GET", body: { groups, rules } })
  await mockResponse(page, { path: rulePutPath, method: "PUT", status: 204 })
  await page.goto(HOME_LAB_URL)
  await page
    .locator("table")
    .getByRole("button", { name: /Policy for/ })
    .click()
  const parent = page.getByRole("checkbox", { name: /^Browsers,/ })
  const chrome = page.getByRole("checkbox", { name: /^Chrome,/ })
  const edge = page.getByRole("checkbox", { name: /^Edge,/ })
  await expect(parent).not.toBeChecked()
  await expect(chrome).toBeEnabled()
  const requests = trackRequests(page, { path: rulePutPath, methods: ["PUT"] })
  const on = {
    ...off,
    assigned: true,
    reason: "Active",
    binding: { override: "on" },
  }
  await mockResponse(page, {
    path,
    method: "GET",
    body: { groups, rules: [{ ...rules[0], state: on }, rules[1]] },
  })
  await Promise.all([waitResponse(page, { path, method: "GET" }), chrome.click()])
  await expect(chrome).toBeEnabled()
  await expect(chrome).toBeChecked()
  await expect(parent).toHaveAttribute("aria-checked", "mixed")
  await expect(edge).not.toBeChecked()
  expect(requests.map((request) => request.postDataJSON())).toEqual([{ override: "on" }])
  await mockResponse(page, { path, method: "GET", body: { groups, rules } })
  await Promise.all([waitResponse(page, { path, method: "GET" }), chrome.click()])
  await expect(parent).not.toBeChecked()
  await expect(edge).not.toBeChecked()
  expect(requests[1].postDataJSON()).toEqual({ override: "inherit" })
})

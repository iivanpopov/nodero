import type { Locator } from "@playwright/test"
import { expect, test } from "@playwright/test"

import { mockSession, mockWorkspaces } from "../playwright/session"
import { mockResponse, trackRequests, waitRequest } from "../playwright/utils"
import { DESIGN } from "./workspaces/constants"

const BASE = "/api/v1/workspaces/1"

const expectCentered = async (dialog: Locator) => {
  await expect(dialog).toBeVisible()
  await expect
    .poll(() =>
      dialog.evaluate((el) => {
        const { left, right, top, bottom } = el.getBoundingClientRect()
        return Math.max(Math.abs(left + right - innerWidth), Math.abs(top + bottom - innerHeight))
      }),
    )
    .toBeLessThan(2)
}

const expectAnchored = async (trigger: Locator) => {
  await expect
    .poll(() =>
      trigger.evaluate((button: HTMLButtonElement) => {
        const popup = button.popoverTargetElement
        if (!popup?.matches(":popover-open")) return false
        const anchor = button.getBoundingClientRect()
        const rect = popup.getBoundingClientRect()
        const gap = Math.max(rect.top - anchor.bottom, anchor.top - rect.bottom)
        return (
          gap >= 0 &&
          gap < 12 &&
          rect.left >= 0 &&
          rect.right <= innerWidth &&
          rect.top >= 0 &&
          rect.bottom <= innerHeight
        )
      }),
    )
    .toBe(true)
}

const SCHEDULE = {
  id: 4,
  name: "Morning",
  timezone: "Europe/Kyiv",
  windows: [{ days: ["mon"], start: "10:00", end: "11:50" }],
}

const RULE = {
  id: 10,
  workspace_id: 1,
  name: "Block Chrome",
  is_active: true,
  collection: "exe",
  action: "deny",
  condition_type: "path",
  condition: { path: { pattern: "chrome.exe" } },
  user_or_group_sid: "S-1-1-0",
  group_ids: [1],
}

test.beforeEach(async ({ page }) => {
  await mockSession(page)
  await mockWorkspaces(page, [DESIGN])
  await mockResponse(page, { path: `${BASE}/rules`, body: [] })
  await mockResponse(page, { path: `${BASE}/variables`, body: { builtins: [], variables: [] } })
  await mockResponse(page, {
    path: `${BASE}/rule-groups`,
    body: [{ id: 1, workspace_id: 1, name: "Browsers", is_active: true }],
  })
  await mockResponse(page, { path: `${BASE}/schedules`, method: "GET", body: [SCHEDULE] })
})

test("Should save manual intervals and copy only the previous weekdays", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 810 })
  await page.goto("/1/schedules")
  await page.getByRole("button", { name: "Create schedule" }).click()
  const dialog = page.getByRole("dialog", { name: "Create schedule" })
  await expectCentered(dialog)
  await dialog.getByRole("textbox", { name: "Name" }).fill("School")
  await dialog.getByRole("button", { name: "Time zone" }).click()
  await dialog.getByLabel("Search time zone").fill("Kyiv")
  await dialog.getByRole("option", { name: "Europe/Kyiv" }).click()
  await dialog.getByLabel("Start of interval 1").fill("10:00")
  await dialog.getByLabel("End of interval 1").fill("11:50")
  await dialog
    .getByRole("group", { name: "Days for interval 1" })
    .getByRole("button", { name: "Wed" })
    .click()
  await dialog.getByRole("button", { name: "Add interval" }).click()
  await expect(dialog.getByLabel("Start of interval 2")).toBeFocused()
  await expect(dialog.getByLabel("Start of interval 2")).toHaveValue("")
  await dialog.getByLabel("Start of interval 2").fill("12:15")
  await dialog.getByLabel("End of interval 2").fill("13:50")
  await dialog
    .getByRole("group", { name: "Days for interval 2" })
    .getByRole("button", { name: "Wed" })
    .click()
  await mockResponse(page, {
    path: `${BASE}/schedules`,
    method: "POST",
    status: 201,
    body: SCHEDULE,
  })
  await Promise.all([
    waitRequest(page, {
      path: `${BASE}/schedules`,
      method: "POST",
      body: {
        name: "School",
        timezone: "Europe/Kyiv",
        windows: [
          { start: "10:00", end: "11:50", days: ["mon", "tue", "thu", "fri"] },
          { start: "12:15", end: "13:50", days: ["mon", "tue", "wed", "thu", "fri"] },
        ],
      },
    }),
    dialog.getByRole("button", { name: "Create", exact: true }).click(),
  ])
  await expect(dialog).toBeHidden()
})

test("Should omit an unchanged schedule when renaming a rule", async ({ page }) => {
  const rule = { ...RULE, schedule_id: SCHEDULE.id }
  await mockResponse(page, { path: `${BASE}/rules`, method: "GET", body: [rule] })
  await mockResponse(page, {
    path: `${BASE}/rules/preview`,
    method: "POST",
    body: { count: 0, max_count: 10, rules: [] },
  })
  const path = `${BASE}/rules/${RULE.id}`
  await mockResponse(page, { path, method: "PATCH", body: rule })
  await page.goto("/1/rules")
  await page.getByRole("button", { name: "Policy for Block Chrome" }).click()
  const dialog = page.getByRole("dialog", { name: "Edit rule", exact: true })
  await dialog.getByRole("textbox", { name: "Name", exact: true }).fill("New name")
  const [req] = await Promise.all([
    waitRequest(page, { path, method: "PATCH" }),
    dialog.getByRole("button", { name: "Save", exact: true }).click(),
  ])
  const body = req.postDataJSON()
  expect(body.name).toBe("New name")
  expect(body.schedule_id).toBeUndefined()
  expect(body.clear_schedule).toBeUndefined()
  expect(body.schedule).toBeUndefined()
})

test("Should omit is_active and unchanged schedule when renaming a rule group", async ({
  page,
}) => {
  const group = {
    id: 1,
    workspace_id: 1,
    name: "Browsers",
    is_active: false,
    schedule_id: SCHEDULE.id,
  }
  await mockResponse(page, { path: `${BASE}/rule-groups`, method: "GET", body: [group] })
  const path = `${BASE}/rule-groups/1`
  await mockResponse(page, { path, method: "PATCH", body: { ...group, name: "Web" } })
  await page.goto("/1/rules")
  await page.getByRole("button", { name: "Edit Browsers", exact: true }).click()
  const dialog = page.getByRole("dialog", { name: "Edit rule group", exact: true })
  await dialog.getByRole("textbox", { name: "Name", exact: true }).fill("Web")
  const [req] = await Promise.all([
    waitRequest(page, { path, method: "PATCH" }),
    dialog.getByRole("button", { name: "Save", exact: true }).click(),
  ])
  const body = req.postDataJSON()
  expect(body.name).toBe("Web")
  expect(body.is_active).toBeUndefined()
  expect(body.schedule_id).toBeUndefined()
  expect(body.clear_schedule).toBeUndefined()
  expect(body.schedule).toBeUndefined()
})

test("Should edit the schedule of an individual rule from the tree", async ({ page }) => {
  await mockResponse(page, {
    path: `${BASE}/rules`,
    method: "GET",
    body: [{ ...RULE, schedule_id: SCHEDULE.id }],
  })
  await mockResponse(page, {
    path: `${BASE}/rules/preview`,
    method: "POST",
    body: { count: 0, max_count: 10, rules: [] },
  })
  const path = `${BASE}/rules/${RULE.id}`
  await mockResponse(page, { path, method: "PATCH", body: { ...RULE, clear_schedule: true } })
  await page.goto("/1/rules")
  await page.getByRole("button", { name: "Policy for Block Chrome" }).click()
  const dialog = page.getByRole("dialog", { name: "Edit rule", exact: true })
  const picker = dialog.getByRole("button", { name: "Schedule", exact: true })
  await expect(picker).toContainText("Morning")
  await picker.click()
  await page.getByRole("option", { name: "Always on (24/7)" }).click()
  const [req] = await Promise.all([
    waitRequest(page, { path, method: "PATCH" }),
    dialog.getByRole("button", { name: "Save", exact: true }).click(),
  ])
  expect(req.postDataJSON().clear_schedule).toBe(true)
  expect(req.postDataJSON().schedule_id).toBeUndefined()
  await expect(dialog).toBeHidden()
})

test("Should keep the end of day when editing a schedule", async ({ page }) => {
  const path = `${BASE}/schedules/${SCHEDULE.id}`
  await mockResponse(page, { path, method: "PUT", body: SCHEDULE })
  await page.goto("/1/schedules")
  await page.getByRole("button", { name: "Edit Morning" }).click()
  const dialog = page.getByRole("dialog", { name: "Edit schedule" })
  await expect(dialog.getByLabel("Start of interval 1")).toHaveValue("10:00")
  await dialog.getByLabel("End of interval 1").fill("00:00")
  await Promise.all([
    waitRequest(page, {
      path,
      method: "PUT",
      body: { windows: [{ days: ["mon"], start: "10:00", end: "24:00" }] },
    }),
    dialog.getByRole("button", { name: "Save", exact: true }).click(),
  ])
  await expect(dialog).toBeHidden()
})

test("Should keep the rule group expanded when interacting with its policy popover", async ({
  page,
}) => {
  await mockResponse(page, {
    path: `${BASE}/rules`,
    body: [RULE],
  })
  await page.goto("/1/rules")
  await expect(page.getByText("Block Chrome")).toBeVisible()

  await page.getByRole("button", { name: "Policy for Browsers" }).click()
  const scheduleButton = page.getByRole("button", { name: "Schedule", exact: true })
  await scheduleButton.click()
  await page.getByRole("option", { name: /Morning/ }).click()
  await page.getByText("Europe/Kyiv").click()
  await page.waitForTimeout(300)

  await expect(page.getByText("Block Chrome")).toBeVisible()
  await expect(scheduleButton).toBeVisible()
})

test("Should apply a schedule to a rule group", async ({ page }) => {
  await page.goto("/1/rules")
  const trigger = page.getByRole("button", { name: "Policy for Browsers" })
  const tooltip = page.getByRole("tooltip")
  await trigger.focus()
  await expect(tooltip).toBeVisible()
  await trigger.click()
  await page.getByRole("button", { name: "Schedule", exact: true }).click()
  await page.getByRole("option", { name: /Morning/ }).click()
  await trigger.hover()
  await expect(tooltip).toBeHidden()
  const path = `${BASE}/rule-groups/1/policy`
  await mockResponse(page, { path, method: "PUT", status: 204 })
  await Promise.all([
    waitRequest(page, {
      path,
      method: "PUT",
      body: { schedule_id: 4 },
    }),
    page.getByRole("button", { name: "Apply" }).click(),
  ])
  await expect(page.getByRole("button", { name: "Apply" })).toBeHidden()
  await expect(trigger).toBeFocused()
  await expect(tooltip).toBeHidden()
  expect(await page.pageErrors()).toEqual([])
})

test("Should send clear_schedule true without schedule_id when selecting always on", async ({
  page,
}) => {
  await page.goto("/1/rules")
  await page.getByRole("button", { name: "Policy for Browsers" }).click()
  await page.getByRole("button", { name: "Schedule", exact: true }).click()
  await page.getByRole("option", { name: "Always on (24/7)" }).click()
  await expect(page.getByText("Runs 24/7 (ignores inherited schedule).")).toBeVisible()

  const path = `${BASE}/rule-groups/1/policy`
  await mockResponse(page, { path, method: "PUT", status: 204 })
  const [req] = await Promise.all([
    waitRequest(page, { path, method: "PUT" }),
    page.getByRole("button", { name: "Apply" }).click(),
  ])
  expect(req.postDataJSON()).toEqual({ clear_schedule: true })
  await expect(page.getByRole("button", { name: "Apply" })).toBeHidden()
})

test("Should explicitly reset the rule group schedule to inherited", async ({ page }) => {
  await mockResponse(page, {
    path: `${BASE}/rule-groups`,
    body: [{ id: 1, workspace_id: 1, name: "Browsers", is_active: true, clear_schedule: true }],
  })
  await page.goto("/1/rules")
  await page.getByRole("button", { name: "Policy for Browsers" }).click()
  await page.getByRole("button", { name: "Schedule", exact: true }).click()
  await page.getByRole("option", { name: "Use inherited schedule" }).click()

  const path = `${BASE}/rule-groups/1/policy`
  await mockResponse(page, { path, method: "PUT", status: 204 })
  const [req] = await Promise.all([
    waitRequest(page, { path, method: "PUT" }),
    page.getByRole("button", { name: "Apply" }).click(),
  ])
  expect(req.postDataJSON()).toEqual({ clear_schedule: false })
  await expect(page.getByRole("button", { name: "Apply" })).toBeHidden()
})

for (const [target, name] of [
  ["rule-groups/1", "Browsers"],
  ["rules/10", "Block Chrome"],
]) {
  test(`Should update only the activity of ${name}`, async ({ page }) => {
    await mockResponse(page, { path: `${BASE}/rules`, body: [{ ...RULE, schedule_id: 4 }] })
    const path = `${BASE}/${target}/active`
    await mockResponse(page, { path, method: "PUT", status: 204 })
    await page.goto("/1/rules")
    const [req] = await Promise.all([
      waitRequest(page, { path, method: "PUT" }),
      page.getByRole("switch", { name: `Toggle ${name}` }).click(),
    ])
    expect(req.postDataJSON()).toEqual({ is_active: false })
  })
}

test("Should allow scheduling an inactive rule group without enabling it", async ({ page }) => {
  await mockResponse(page, {
    path: `${BASE}/rule-groups`,
    body: [{ id: 1, workspace_id: 1, name: "Browsers", is_active: false }],
  })
  await page.goto("/1/rules")
  await page.getByRole("button", { name: "Policy for Browsers" }).click()
  await page.getByRole("button", { name: "Schedule", exact: true }).click()
  await page.getByRole("option", { name: "Morning" }).click()
  const path = `${BASE}/rule-groups/1/policy`
  await mockResponse(page, { path, method: "PUT", status: 204 })
  const [req] = await Promise.all([
    waitRequest(page, { path, method: "PUT" }),
    page.getByRole("button", { name: "Apply" }).click(),
  ])
  expect(req.postDataJSON()).toEqual({ schedule_id: 4 })
})

for (const target of ["rule", "group"] as const) {
  test(`Should create a schedule with a ${target} in one request`, async ({ page }) => {
    const path = `${BASE}/${target === "rule" ? "rules" : "rule-groups"}`
    const posts = trackRequests(page, { path: `${BASE}/schedules`, methods: ["POST"] })
    await mockResponse(page, {
      path,
      method: "POST",
      status: 201,
      body: { id: 10, schedule_id: 5 },
    })
    await mockResponse(page, {
      path: `${BASE}/rules/preview`,
      method: "POST",
      body: { count: 0, max_count: 10, rules: [] },
    })
    await page.goto("/1/rules")
    await page.getByRole("button", { name: `Create ${target}`, exact: true }).click()
    const dialog = page.getByRole("dialog", {
      name: target === "rule" ? "Create rule" : "Create rule group",
      exact: true,
    })
    await dialog.getByRole("textbox", { name: "Name", exact: true }).fill("School")
    if (target === "rule") await dialog.getByLabel("Path pattern").fill("chrome.exe")
    await dialog.getByRole("button", { name: "Schedule", exact: true }).click()
    await page.getByRole("option", { name: "Create schedule" }).click()
    await expect(page.locator("dialog:modal")).toHaveCount(1)
    await dialog.getByLabel("Schedule name").fill("Class")
    await dialog.getByLabel("Start of interval 1").fill("08:00")
    await dialog.getByLabel("End of interval 1").fill("12:00")
    const [req] = await Promise.all([
      waitRequest(page, { path, method: "POST" }),
      dialog.getByRole("button", { name: "Create", exact: true }).click(),
    ])
    const body = req.postDataJSON()
    expect(body.name).toBe("School")
    expect(body.schedule).toEqual({
      name: "Class",
      timezone: expect.any(String),
      windows: [{ days: ["mon", "tue", "wed", "thu", "fri"], start: "08:00", end: "12:00" }],
    })
    expect(body.schedule_id).toBeUndefined()
    expect(body.clear_schedule).toBeUndefined()
    await expect(dialog).toBeHidden()
    expect(posts).toHaveLength(0)
  })
}

test("Should reject overlaps and discard a cancelled schedule draft", async ({ page }) => {
  const posts = trackRequests(page, { path: `${BASE}/schedules`, methods: ["POST"] })
  await page.goto("/1/rules")
  const create = page.getByRole("button", { name: "Create group" })
  await create.click()
  const dialog = page.getByRole("dialog", { name: "Create rule group" })
  await dialog.getByRole("textbox", { name: "Name", exact: true }).fill("Games")
  const picker = dialog.getByRole("button", { name: "Schedule", exact: true })
  await picker.click()
  await page.getByRole("option", { name: "Create schedule" }).click()
  await dialog.getByLabel("Schedule name").fill("Test")
  await dialog.getByLabel("Start of interval 1").fill("10:00")
  await dialog.getByLabel("End of interval 1").fill("11:00")
  await dialog.getByRole("button", { name: "Add interval" }).click()
  await dialog.getByLabel("Start of interval 2").fill("10:30")
  await dialog.getByLabel("End of interval 2").fill("12:00")
  await dialog.getByRole("button", { name: "Create", exact: true }).click()
  await expect(dialog.getByRole("alert")).toContainText("overlap")
  await dialog.getByRole("button", { name: "Cancel" }).click()
  await create.click()
  await expect(picker).toContainText("Use inherited schedule")
  await expect(dialog.getByLabel("Schedule name")).toHaveCount(0)
  expect(posts).toHaveLength(0)
})

test.describe("Mobile pickers", () => {
  test.use({ viewport: { width: 320, height: 568 }, hasTouch: true })

  test("Should keep the schedule picker anchored when the viewport changes", async ({ page }) => {
    await page.goto("/1/rules")
    const trigger = page.getByRole("button", { name: "Policy for Browsers" })
    await trigger.tap()
    await expectAnchored(trigger)
    await page.getByRole("button", { name: "Schedule", exact: true }).tap()
    await page.getByRole("option", { name: /Morning/ }).tap()
    await page.setViewportSize({ width: 740, height: 360 })
    await expectAnchored(trigger)
    await expect(page.getByText("Europe/Kyiv")).toBeVisible()
    await page.getByRole("button", { name: "Cancel" }).tap()
    await expect(page.getByRole("button", { name: "Apply" })).toBeHidden()
  })

  test("Should pick an icon without opening a second modal", async ({ page }) => {
    await mockResponse(page, { path: "/icons/logos/index.json", body: ["github"] })
    await page.goto("/1/rules")
    await page.getByRole("button", { name: "Create group" }).tap()
    const dialog = page.getByRole("dialog", { name: "Create rule group" })
    await expectCentered(dialog)
    const trigger = dialog.getByRole("button", { name: "Pick icon" })
    await trigger.tap()
    await expectAnchored(trigger)
    await expect(page.locator("dialog:modal")).toHaveCount(1)
    await page.getByRole("option", { name: "github" }).tap()
    await expect(dialog.getByRole("button", { name: "Change icon (github)" })).toBeVisible()
  })
})

test("Should open the icon picker in Create rule group without submitting", async ({ page }) => {
  await page.goto("/1/rules")
  await page.getByRole("button", { name: "Create group" }).click()
  const dialog = page.getByRole("dialog", { name: "Create rule group" })
  const name = dialog.getByRole("textbox", { name: "Name" })

  await expect(name).toHaveValue("")
  expect(await name.evaluate((el) => el.matches(":user-invalid"))).toBe(false)

  await dialog.getByRole("button", { name: "Pick icon" }).click()
  await expect(dialog).toBeVisible()
  expect(await name.evaluate((el) => el.matches(":user-invalid"))).toBe(false)
  await expect(page.getByRole("tab", { name: "Logos" })).toBeVisible()

  await page.keyboard.press("Escape")
  await name.fill("Games")
  await dialog.getByRole("button", { name: "Pick icon" }).click()
  await expect(dialog).toBeVisible()
  await expect(page.getByRole("tab", { name: "Logos" })).toBeVisible()
})

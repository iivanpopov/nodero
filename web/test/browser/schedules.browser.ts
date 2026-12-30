import type { Locator } from "@playwright/test"
import { expect, test } from "@playwright/test"

import { mockSession, mockWorkspaces } from "../playwright/session"
import { mockResponse, waitRequest } from "../playwright/utils"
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

test("Should generate editable slots and save their local times", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 810 })
  await page.goto("/1/schedules")
  await page.getByRole("button", { name: "Create schedule" }).click()
  const dialog = page.getByRole("dialog", { name: "Create schedule" })
  await expectCentered(dialog)
  await dialog.getByRole("textbox", { name: "Name" }).fill("School")
  await dialog.getByRole("button", { name: "Time zone" }).click()
  await dialog.getByLabel("Search time zone").fill("Kyiv")
  await dialog.getByRole("option", { name: "Europe/Kyiv" }).click()
  await dialog.getByRole("button", { name: "Add slot" }).click()
  await expect(dialog.getByLabel("Start of slot 1")).toHaveValue("09:00")
  await dialog.getByLabel("Count").fill("2")
  await dialog.getByRole("button", { name: "Generate slots" }).click()
  const confirmation = page.getByRole("alertdialog", { name: "Replace time slots" })
  await expectCentered(confirmation)
  await confirmation.getByRole("button", { name: "Cancel" }).click()
  await expect(dialog.getByLabel("Start of slot 1")).toHaveValue("09:00")
  await dialog.getByRole("button", { name: "Generate slots" }).click()
  await confirmation.getByRole("button", { name: "Replace" }).click()
  await expect(dialog.getByLabel("Start of slot 2")).toHaveValue("12:00")
  await expect(dialog.getByLabel("Start of slot 3")).toHaveCount(0)
  await dialog.getByLabel("Start of slot 2").fill("12:15")
  await dialog
    .getByRole("group", { name: "Days for slot 2" })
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
          { start: "10:00", end: "11:50" },
          { start: "12:15", end: "13:50", days: ["mon", "tue", "thu", "fri"] },
        ],
      },
    }),
    dialog.getByRole("button", { name: "Create", exact: true }).click(),
  ])
  await expect(dialog).toBeHidden()
})

test("Should keep the rule group expanded when interacting with its policy popover", async ({
  page,
}) => {
  await mockResponse(page, {
    path: `${BASE}/rules`,
    body: [
      {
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
      },
    ],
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
      body: { is_active: true, schedule_id: 4 },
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
  expect(req.postDataJSON()).toEqual({ is_active: true, clear_schedule: true })
  await expect(page.getByRole("button", { name: "Apply" })).toBeHidden()
})

test("Should send only is_active true when resetting rule group schedule to default", async ({
  page,
}) => {
  await mockResponse(page, {
    path: `${BASE}/rule-groups`,
    body: [{ id: 1, workspace_id: 1, name: "Browsers", is_active: true, clear_schedule: true }],
  })
  await page.goto("/1/rules")
  await page.getByRole("button", { name: "Policy for Browsers" }).click()
  await page.getByRole("button", { name: "Schedule", exact: true }).click()
  await page.getByRole("option", { name: "Use default schedule" }).click()

  const path = `${BASE}/rule-groups/1/policy`
  await mockResponse(page, { path, method: "PUT", status: 204 })
  const [req] = await Promise.all([
    waitRequest(page, { path, method: "PUT" }),
    page.getByRole("button", { name: "Apply" }).click(),
  ])
  expect(req.postDataJSON()).toEqual({ is_active: true })
  await expect(page.getByRole("button", { name: "Apply" })).toBeHidden()
})

test("Should toggle a rule group globally via PUT /rule-groups/{id}/policy", async ({ page }) => {
  await mockResponse(page, {
    path: `${BASE}/rule-groups`,
    body: [{ id: 1, workspace_id: 1, name: "Browsers", is_active: true, schedule_id: 4 }],
  })
  await page.goto("/1/rules")

  const path = `${BASE}/rule-groups/1/policy`
  await mockResponse(page, { path, method: "PUT", status: 204 })
  const [req] = await Promise.all([
    waitRequest(page, { path, method: "PUT" }),
    page.getByRole("switch", { name: "Toggle Browsers" }).click(),
  ])
  expect(req.postDataJSON()).toEqual({ is_active: false })
})

test("Should hide schedule selector when rule group is inactive", async ({ page }) => {
  await mockResponse(page, {
    path: `${BASE}/rule-groups`,
    body: [{ id: 1, workspace_id: 1, name: "Browsers", is_active: false }],
  })
  await page.goto("/1/rules")
  await page.getByRole("button", { name: "Policy for Browsers" }).click()
  await expect(page.getByRole("button", { name: "Schedule", exact: true })).toHaveCount(0)
  await expect(page.getByText("Enable this rule group to assign a schedule.")).toBeVisible()
})

test("Should keep other weekdays when regenerating Monday", async ({ page }) => {
  await page.goto("/1/schedules")
  await page.getByRole("button", { name: "Create schedule" }).click()
  const dialog = page.getByRole("dialog", { name: "Create schedule" })

  await dialog.getByRole("button", { name: "Add slot" }).click()
  await expect(dialog.getByLabel("Start of slot 1")).toBeFocused()
  const days = dialog.getByRole("group", { name: "Generator days" })
  await days.getByRole("button", { name: "Tue" }).click()
  await days.getByRole("button", { name: "Wed" }).click()
  await days.getByRole("button", { name: "Thu" }).click()
  await days.getByRole("button", { name: "Fri" }).click()

  await dialog.getByLabel("Count").fill("1")
  await dialog.getByRole("button", { name: "Generate slots" }).click()
  const confirmation = page.getByRole("alertdialog", { name: "Replace time slots" })
  await expect(confirmation.getByRole("listitem")).toContainText("Mon 09:00")
  await confirmation.getByRole("button", { name: "Replace" }).click()

  const original = dialog.getByRole("group", { name: "Days for slot 1" })
  await expect(original.getByRole("button", { name: "Mon" })).toHaveAttribute(
    "aria-pressed",
    "false",
  )
  await expect(original.getByRole("button", { name: "Tue" })).toHaveAttribute(
    "aria-pressed",
    "true",
  )
  await expect(dialog.getByLabel("Start of slot 1")).toHaveValue("09:00")
  await expect(dialog.getByLabel("Start of slot 2")).toHaveValue("10:00")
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

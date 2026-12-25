import { expect, test } from "@playwright/test"

import { mockSession, mockWorkspaces } from "../playwright/session"

const WORKSPACE = { id: 1, name: "Home", created_at: "2026-01-01T00:00:00Z" }
const PREFERENCES_URL = "/settings"
const MOTION_SWITCH_NAME = "Disable animations"
const MOTION_ATTRIBUTE = "data-motion"
const REDUCED_MOTION = "reduced"

test("Should persist disabled animations across reloads and restore them when switched off", async ({
  page,
}) => {
  await mockSession(page)
  await mockWorkspaces(page, [WORKSPACE])
  await page.goto(PREFERENCES_URL)

  const toggle = page.getByRole("switch", { name: MOTION_SWITCH_NAME })
  const root = page.locator("html")
  await toggle.check()
  await expect(root).toHaveAttribute(MOTION_ATTRIBUTE, REDUCED_MOTION)

  await page.reload()
  await expect(toggle).toBeChecked()
  await expect(root).toHaveAttribute(MOTION_ATTRIBUTE, REDUCED_MOTION)

  await toggle.uncheck()
  await expect(root).not.toHaveAttribute(MOTION_ATTRIBUTE)
})

test("Should keep animations enabled after quickly toggling the switch twice", async ({ page }) => {
  await mockSession(page)
  await mockWorkspaces(page, [WORKSPACE])
  await page.goto(PREFERENCES_URL)

  const toggle = page.getByRole("switch", { name: MOTION_SWITCH_NAME })
  await toggle.dblclick()
  await toggle.evaluate(async (element) => {
    await Promise.allSettled(
      element.getAnimations({ subtree: true }).map((animation) => animation.finished),
    )
  })

  await expect(toggle).not.toBeChecked()
  await expect(page.locator("html")).not.toHaveAttribute(MOTION_ATTRIBUTE)
})

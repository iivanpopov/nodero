import { expect, it } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import PopoverBare from "../../../../tests/fixtures/popover/popover-bare.svelte"
import PopoverBasic from "../../../../tests/fixtures/popover/popover-basic.svelte"
import PopoverPair from "../../../../tests/fixtures/popover/popover-pair.svelte"
import PopoverPolymorphic from "../../../../tests/fixtures/popover/popover-polymorphic.svelte"
import { render } from "../../../../tests/render"
import { Popover } from "../../../index"

const getRect = async (testId: string) => {
  const el = page.getByTestId(testId).element()
  await Promise.all(el.getAnimations().map((animation) => animation.finished))
  return el.getBoundingClientRect()
}

it("Should toggle open state and close with the close button", async () => {
  render(PopoverBasic)
  const trigger = page.getByTestId("trigger")
  const popup = page.getByTestId("popup")

  await expect.element(popup).not.toBeVisible()

  await trigger.click()
  await expect.element(popup).toBeVisible()
  expect(popup.element().matches(":popover-open")).toBe(true)

  await trigger.click()
  await expect.element(popup).not.toBeVisible()

  await trigger.click()
  await expect.element(popup).toBeVisible()

  await page.getByTestId("close").click()
  await expect.element(popup).not.toBeVisible()
})

it("Should stay open on repeated clicks when action is show", async () => {
  render(PopoverBasic, { action: "show" })
  const trigger = page.getByTestId("trigger")
  const popup = page.getByTestId("popup")

  await trigger.click()
  await expect.element(popup).toBeVisible()

  await trigger.click()
  await expect.element(popup).toBeVisible()
})

it("Should dismiss on Escape and outside click, but stay open on inside click", async () => {
  render(PopoverBasic)
  const trigger = page.getByTestId("trigger")
  const popup = page.getByTestId("popup")

  await trigger.click()
  await expect.element(popup).toBeVisible()

  await popup.click()
  await expect.element(popup).toBeVisible()

  await userEvent.keyboard("{Escape}")
  await expect.element(popup).not.toBeVisible()

  await trigger.click()
  await expect.element(popup).toBeVisible()

  await userEvent.click(document.body, { position: { x: 4, y: 4 } })
  await expect.element(popup).not.toBeVisible()
})

it("Should close the first auto popover when another auto popover opens", async () => {
  render(PopoverPair, { firstMode: "auto", secondMode: "auto" })
  const firstPopup = page.getByTestId("first-popup")
  const secondPopup = page.getByTestId("second-popup")

  await page.getByTestId("first-trigger").click()
  await expect.element(firstPopup).toBeVisible()

  await page.getByTestId("second-trigger").click()
  await expect.element(secondPopup).toBeVisible()
  await expect.element(firstPopup).not.toBeVisible()
})

it("Should keep manual popovers open together until explicitly closed", async () => {
  render(PopoverPair, { firstMode: "manual", secondMode: "manual" })
  const firstPopup = page.getByTestId("first-popup")
  const secondPopup = page.getByTestId("second-popup")

  await page.getByTestId("first-trigger").click()
  await page.getByTestId("second-trigger").click()
  await expect.element(firstPopup).toBeVisible()
  await expect.element(secondPopup).toBeVisible()

  await userEvent.click(document.body, { position: { x: 4, y: 4 } })
  await userEvent.keyboard("{Escape}")
  await expect.element(firstPopup).toBeVisible()
  await expect.element(secondPopup).toBeVisible()

  await page.getByTestId("first-close").click()
  await expect.element(firstPopup).not.toBeVisible()
  await expect.element(secondPopup).toBeVisible()
})

it("Should keep an auto popover open when a hint popover opens", async () => {
  render(PopoverPair, { firstMode: "auto", secondMode: "hint" })
  const firstPopup = page.getByTestId("first-popup")
  const secondPopup = page.getByTestId("second-popup")

  await page.getByTestId("first-trigger").click()
  await expect.element(firstPopup).toBeVisible()

  await page.getByTestId("second-trigger").click()
  await expect.element(firstPopup).toBeVisible()
  await expect.element(secondPopup).toBeVisible()
})

it("Should position below the trigger aligned to the start with custom offset", async () => {
  render(PopoverBasic, { side: "bottom", align: "start", sideOffset: 12 })
  await page.getByTestId("trigger").click()
  await expect.element(page.getByTestId("popup")).toBeVisible()

  const triggerRect = await getRect("trigger")
  const popupRect = await getRect("popup")

  expect(popupRect.top - triggerRect.bottom).toBeCloseTo(12, 0)
  expect(popupRect.left).toBeCloseTo(triggerRect.left, 0)
})

it("Should position centered above the trigger with default offset", async () => {
  render(PopoverBasic, { side: "top", align: "center" })
  await page.getByTestId("trigger").click()
  await expect.element(page.getByTestId("popup")).toBeVisible()

  const triggerRect = await getRect("trigger")
  const popupRect = await getRect("popup")
  const triggerCenterX = triggerRect.left + triggerRect.width / 2
  const popupCenterX = popupRect.left + popupRect.width / 2

  expect(triggerRect.top - popupRect.bottom).toBeCloseTo(6, 0)
  expect(popupCenterX).toBeCloseTo(triggerCenterX, 0)
})

it("Should position centered vertically to the right of the trigger", async () => {
  render(PopoverBasic, { side: "right", align: "center" })
  await page.getByTestId("trigger").click()
  await expect.element(page.getByTestId("popup")).toBeVisible()

  const triggerRect = await getRect("trigger")
  const popupRect = await getRect("popup")
  const triggerCenterY = triggerRect.top + triggerRect.height / 2
  const popupCenterY = popupRect.top + popupRect.height / 2

  expect(popupRect.left - triggerRect.right).toBeCloseTo(6, 0)
  expect(popupCenterY).toBeCloseTo(triggerCenterY, 0)
})

it("Should align the start edge on the right in RTL", async () => {
  const previousDir = document.documentElement.dir
  document.documentElement.dir = "rtl"
  try {
    render(PopoverBasic, { side: "bottom", align: "start" })
    await page.getByTestId("trigger").click()
    await expect.element(page.getByTestId("popup")).toBeVisible()

    const triggerRect = await getRect("trigger")
    const popupRect = await getRect("popup")

    expect(popupRect.right).toBeCloseTo(triggerRect.right, 0)
  } finally {
    document.documentElement.dir = previousDir
  }
})

it("Should flip above the trigger near the bottom viewport edge", async () => {
  render(PopoverBasic, {
    side: "bottom",
    align: "center",
    triggerStyle: "position: fixed; bottom: 8px; left: 50%; translate: -50% 0;",
  })
  await page.getByTestId("trigger").click()
  await expect.element(page.getByTestId("popup")).toBeVisible()

  const triggerRect = await getRect("trigger")
  const popupRect = await getRect("popup")

  expect(popupRect.bottom).toBeLessThanOrEqual(triggerRect.top)
})

it("Should link title and description only when they are rendered", () => {
  const withAll = render(PopoverBasic)
  const popupEl = page.getByTestId("popup").element()
  const titleEl = page.getByTestId("title").element()
  const descriptionEl = page.getByTestId("description").element()

  expect(popupEl.getAttribute("aria-labelledby")).toBe(titleEl.id)
  expect(popupEl.getAttribute("aria-describedby")).toBe(descriptionEl.id)
  withAll.unmount()

  render(PopoverBare)
  const popupWithout = page.getByTestId("popup").element()
  expect(popupWithout.getAttribute("aria-labelledby")).toBeNull()
  expect(popupWithout.getAttribute("aria-describedby")).toBeNull()
})

it("Should render through the render snippet and merge props", async () => {
  render(PopoverPolymorphic)
  const trigger = page.getByTestId("trigger")
  const triggerEl = trigger.element() as HTMLButtonElement
  const closeEl = page.getByTestId("close").element() as HTMLButtonElement
  const popupEl = page.getByTestId("popup").element()

  expect(triggerEl.classList.contains("nds-button")).toBe(true)
  expect(triggerEl.classList.contains("custom-trigger")).toBe(true)
  expect(triggerEl.style.letterSpacing).toBe("0.02em")
  expect(triggerEl.getAttribute("popovertarget")).toBe(popupEl.id)
  expect(triggerEl.getAttribute("popovertargetaction")).toBe("toggle")

  expect(closeEl.classList.contains("nds-button")).toBe(true)
  expect(closeEl.classList.contains("custom-close")).toBe(true)
  expect(closeEl.getAttribute("popovertarget")).toBe(popupEl.id)
  expect(closeEl.getAttribute("popovertargetaction")).toBe("hide")

  await trigger.click()
  await expect.element(page.getByTestId("popup")).toBeVisible()

  await page.getByTestId("close").click()
  await expect.element(page.getByTestId("popup")).not.toBeVisible()
})

it("Should require Popover context", () => {
  expect(() => render(Popover.Trigger)).toThrow()
  expect(() => render(Popover.Popup)).toThrow()
})

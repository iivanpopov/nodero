import { expect, it, vi } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import DialogBare from "../../../../tests/fixtures/dialog/dialog-bare.svelte"
import DialogBasic from "../../../../tests/fixtures/dialog/dialog-basic.svelte"
import DialogForm from "../../../../tests/fixtures/dialog/dialog-form.svelte"
import DialogPolymorphic from "../../../../tests/fixtures/dialog/dialog-polymorphic.svelte"
import { render } from "../../../../tests/render"
import { Dialog } from "../../../index"

const getDialog = () => {
  const el = document.querySelector<HTMLDialogElement>('[data-testid="popup"]')
  if (!el) throw new Error("Dialog popup element not found")
  return el
}

it("Should open as a modal and close with the close button", async () => {
  render(DialogBasic)
  const trigger = page.getByTestId("trigger")
  const popup = page.getByTestId("popup")

  await expect.element(popup).not.toBeVisible()

  await trigger.click()
  await expect.element(popup).toBeVisible()
  expect(getDialog().matches(":modal")).toBe(true)

  await page.getByTestId("close").click()
  await expect.element(popup).not.toBeVisible()
  expect(getDialog().open).toBe(false)
})

it("Should dismiss on Escape and backdrop click by default", async () => {
  render(DialogBasic)
  const trigger = page.getByTestId("trigger")
  const popup = page.getByTestId("popup")

  await trigger.click()
  await expect.element(popup).toBeVisible()

  await userEvent.keyboard("{Escape}")
  await expect.element(popup).not.toBeVisible()

  await trigger.click()
  await expect.element(popup).toBeVisible()

  await popup.click()
  await expect.element(popup).toBeVisible()

  await userEvent.click(document.body, { position: { x: 4, y: 4 } })
  await expect.element(popup).not.toBeVisible()
})

it("Should dismiss on Escape but stay open on backdrop click for close requests only", async () => {
  render(DialogBasic, { closedby: "closerequest" })
  const popup = page.getByTestId("popup")

  await page.getByTestId("trigger").click()
  await expect.element(popup).toBeVisible()

  await userEvent.click(document.body, { position: { x: 4, y: 4 } })
  await expect.element(popup).toBeVisible()

  await userEvent.keyboard("{Escape}")
  await expect.element(popup).not.toBeVisible()
})

it("Should stay open on Escape and backdrop click when dismissal is disabled", async () => {
  render(DialogBasic, { closedby: "none" })
  const popup = page.getByTestId("popup")

  await page.getByTestId("trigger").click()
  await expect.element(popup).toBeVisible()

  await userEvent.click(document.body, { position: { x: 4, y: 4 } })
  await expect.element(popup).toBeVisible()

  await userEvent.keyboard("{Escape}")
  await expect.element(popup).toBeVisible()

  await page.getByTestId("close").click()
  await expect.element(popup).not.toBeVisible()
})

it("Should allow cancelling a close request and pass the return value on close", async () => {
  let shouldCancel = true
  const onCancel = vi.fn((event: Event) => {
    if (shouldCancel) event.preventDefault()
  })
  const onClose = vi.fn()

  render(DialogBasic, {
    closeCommand: "request-close",
    closeValue: "dismissed",
    onCancel,
    onClose,
  })

  const popup = page.getByTestId("popup")
  await page.getByTestId("trigger").click()
  await expect.element(popup).toBeVisible()

  await page.getByTestId("close").click()
  expect(onCancel).toHaveBeenCalledTimes(1)
  await expect.element(popup).toBeVisible()

  shouldCancel = false
  await page.getByTestId("close").click()
  await expect.element(popup).not.toBeVisible()
  expect(onClose).toHaveBeenCalledWith("dismissed")
})

it("Should close on dialog form submit and pass the return value", async () => {
  const onClose = vi.fn()
  render(DialogForm, { onClose })

  const popup = page.getByTestId("popup")
  await page.getByTestId("trigger").click()
  await expect.element(popup).toBeVisible()

  await page.getByTestId("form-submit").click()
  await expect.element(popup).not.toBeVisible()
  expect(onClose).toHaveBeenCalledWith("confirmed")
})

it("Should link title and description only when they are rendered", () => {
  const withAll = render(DialogBasic)
  const dialogWithAll = getDialog()
  const title = page.getByTestId("title").element()
  const description = page.getByTestId("description").element()

  expect(dialogWithAll.getAttribute("aria-labelledby")).toBe(title.id)
  expect(dialogWithAll.getAttribute("aria-describedby")).toBe(description.id)
  withAll.unmount()

  render(DialogBare)
  const dialogWithout = getDialog()
  expect(dialogWithout.getAttribute("aria-labelledby")).toBeNull()
  expect(dialogWithout.getAttribute("aria-describedby")).toBeNull()
})

it("Should render through the render snippet and merge props", async () => {
  render(DialogPolymorphic)
  const trigger = page.getByTestId("trigger")
  const triggerEl = trigger.element() as HTMLButtonElement
  const closeEl = page.getByTestId("close").element() as HTMLButtonElement
  const dialogEl = getDialog()

  expect(triggerEl.classList.contains("nds-button")).toBe(true)
  expect(triggerEl.classList.contains("custom-trigger")).toBe(true)
  expect(triggerEl.style.letterSpacing).toBe("0.02em")
  expect(triggerEl.getAttribute("commandfor")).toBe(dialogEl.id)
  expect(triggerEl.getAttribute("command")).toBe("show-modal")

  expect(closeEl.classList.contains("nds-button")).toBe(true)
  expect(closeEl.classList.contains("custom-close")).toBe(true)
  expect(closeEl.getAttribute("commandfor")).toBe(dialogEl.id)

  await trigger.click()
  await expect.element(page.getByTestId("popup")).toBeVisible()

  await page.getByTestId("close").click()
  await expect.element(page.getByTestId("popup")).not.toBeVisible()
})

it("Should require Dialog context", () => {
  expect(() => render(Dialog.Trigger)).toThrow()
  expect(() => render(Dialog.Popup)).toThrow()
})

import { expect, it, vi } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../tests/contract"
import DialogBare from "../../../tests/fixtures/dialog/bare.svelte"
import DialogDefault from "../../../tests/fixtures/dialog/default.svelte"
import DialogForm from "../../../tests/fixtures/dialog/form.svelte"
import DialogPolymorphic from "../../../tests/fixtures/dialog/polymorphic.svelte"
import { render } from "../../../tests/render"
import { Dialog } from "../../index"

const getDialog = () => {
  const el = document.querySelector<HTMLDialogElement>('[data-testid="popup"]')
  if (!el) throw new Error("Dialog popup element not found")
  return el
}

describeContract({ default: DialogDefault, polymorphic: DialogPolymorphic }, ({ component }) => {
  it("Should open as a modal and close with the close button", async () => {
    render(component)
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
    render(component)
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
    render(component, { closedby: "closerequest" })
    const popup = page.getByTestId("popup")

    await page.getByTestId("trigger").click()
    await expect.element(popup).toBeVisible()

    await userEvent.click(document.body, { position: { x: 4, y: 4 } })
    await expect.element(popup).toBeVisible()

    await userEvent.keyboard("{Escape}")
    await expect.element(popup).not.toBeVisible()
  })

  it("Should stay open on Escape and backdrop click when dismissal is disabled", async () => {
    render(component, { closedby: "none" })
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

    render(component, {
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

  it("Should link title and description when rendered", () => {
    render(component)
    const dialog = getDialog()
    const title = page.getByTestId("title").element()
    const description = page.getByTestId("description").element()

    expect(dialog.getAttribute("aria-labelledby")).toBe(title.id)
    expect(dialog.getAttribute("aria-describedby")).toBe(description.id)
  })

  it("Should support class, style, --style-props, and @attach on every part", async () => {
    const attachments: AttachmentLog = {}
    const mounted = render(component, { attachments })

    await page.getByTestId("trigger").click()
    await expect.element(page.getByTestId("popup")).toBeVisible()

    const parts = ["trigger", "popup", "title", "description", "close"] as const
    parts.forEach((part) => {
      expectSvelteApi(page.getByTestId(part).element(), part, attachments)
    })

    mounted.unmount()
    expectAttachmentsCleared(parts, attachments)
  })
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

it("Should omit aria labels when title and description are absent", () => {
  render(DialogBare)
  const dialogWithout = getDialog()
  expect(dialogWithout.getAttribute("aria-labelledby")).toBeNull()
  expect(dialogWithout.getAttribute("aria-describedby")).toBeNull()
})

it("Should render custom elements through render", () => {
  render(DialogPolymorphic)
  const triggerEl = page.getByTestId("trigger").element()
  const dialogEl = getDialog()

  expect(triggerEl.getAttribute("commandfor")).toBe(dialogEl.id)
  expect(page.getByTestId("title").element().tagName).toBe("H2")
  expect(page.getByTestId("description").element().tagName).toBe("DIV")
})

it("Should require Dialog context", () => {
  expect(() => render(Dialog.Trigger)).toThrow()
  expect(() => render(Dialog.Popup)).toThrow()
})

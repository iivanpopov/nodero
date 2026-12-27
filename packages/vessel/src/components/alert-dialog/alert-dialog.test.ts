import { expect, it, vi } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../tests/contract"
import AlertDialogDefault from "../../../tests/fixtures/alert-dialog/default.svelte"
import AlertDialogPolymorphic from "../../../tests/fixtures/alert-dialog/polymorphic.svelte"
import { render } from "../../../tests/render"
import { AlertDialog } from "../../index"

const TRIGGER_TEST_ID = "trigger"
const POPUP_TEST_ID = "popup"
const TITLE_TEST_ID = "title"
const DESCRIPTION_TEST_ID = "description"
const CANCEL_TEST_ID = "cancel"
const CONFIRM_TEST_ID = "confirm"

describeContract(
  { default: AlertDialogDefault, polymorphic: AlertDialogPolymorphic },
  ({ component }) => {
    it("Should expose alertdialog semantics, link labels, and autofocus cancel", async () => {
      render(component)
      const popup = page.getByTestId(POPUP_TEST_ID)
      const popupEl = popup.element()
      const titleEl = page.getByTestId(TITLE_TEST_ID).element()
      const descriptionEl = page.getByTestId(DESCRIPTION_TEST_ID).element()

      expect(popupEl.getAttribute("role")).toBe("alertdialog")
      expect(popupEl.getAttribute("aria-labelledby")).toBe(titleEl.id)
      expect(popupEl.getAttribute("aria-describedby")).toBe(descriptionEl.id)

      await page.getByTestId(TRIGGER_TEST_ID).click()
      await expect.element(popup).toBeVisible()
      expect(popupEl.matches(":modal")).toBe(true)
      expect(document.activeElement).toBe(page.getByTestId(CANCEL_TEST_ID).element())
    })

    it("Should ignore backdrop clicks and dismiss on Escape or cancel by default", async () => {
      render(component)
      const popup = page.getByTestId(POPUP_TEST_ID)

      await page.getByTestId(TRIGGER_TEST_ID).click()
      await expect.element(popup).toBeVisible()

      await userEvent.click(document.body, { position: { x: 4, y: 4 } })
      await expect.element(popup).toBeVisible()

      await userEvent.keyboard("{Escape}")
      await expect.element(popup).not.toBeVisible()

      await page.getByTestId(TRIGGER_TEST_ID).click()
      await expect.element(popup).toBeVisible()

      await page.getByTestId(CANCEL_TEST_ID).click()
      await expect.element(popup).not.toBeVisible()
    })

    it("Should stay open on Escape when closedby is none", async () => {
      render(component, { closedby: "none" })
      const popup = page.getByTestId(POPUP_TEST_ID)

      await page.getByTestId(TRIGGER_TEST_ID).click()
      await expect.element(popup).toBeVisible()

      await userEvent.keyboard("{Escape}")
      await expect.element(popup).toBeVisible()

      await page.getByTestId(CANCEL_TEST_ID).click()
      await expect.element(popup).not.toBeVisible()
    })

    it("Should invoke confirm handler", async () => {
      const onConfirm = vi.fn()
      render(component, { onConfirm })

      await page.getByTestId(TRIGGER_TEST_ID).click()
      await page.getByTestId(CONFIRM_TEST_ID).click()
      expect(onConfirm).toHaveBeenCalledTimes(1)
    })

    it("Should support class, style, --style-props, and @attach on every part", async () => {
      const attachments: AttachmentLog = {}
      const mounted = render(component, { attachments })

      await page.getByTestId(TRIGGER_TEST_ID).click()
      await expect.element(page.getByTestId(POPUP_TEST_ID)).toBeVisible()

      const parts = [
        [TRIGGER_TEST_ID, "trigger"],
        [POPUP_TEST_ID, "popup"],
        [TITLE_TEST_ID, "title"],
        [DESCRIPTION_TEST_ID, "description"],
        [CANCEL_TEST_ID, "close"],
      ] as const

      parts.forEach(([testId, part]) => {
        expectSvelteApi(page.getByTestId(testId).element(), part, attachments)
      })

      mounted.unmount()
      expectAttachmentsCleared(
        parts.map(([, part]) => part),
        attachments,
      )
    })
  },
)

it("Should render custom elements through render", () => {
  render(AlertDialogPolymorphic)

  expect(page.getByTestId(TITLE_TEST_ID).element().tagName).toBe("H2")
  expect(page.getByTestId(DESCRIPTION_TEST_ID).element().tagName).toBe("DIV")
})

it("Should require AlertDialog context", () => {
  expect(() => render(AlertDialog.Trigger)).toThrow()
  expect(() => render(AlertDialog.Popup)).toThrow()
})

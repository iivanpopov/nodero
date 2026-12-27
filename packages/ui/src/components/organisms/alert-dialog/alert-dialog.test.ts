import { expect, it } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../../tests/contract"
import AlertDialogDefault from "../../../../tests/fixtures/alert-dialog/default.svelte"
import AlertDialogPolymorphic from "../../../../tests/fixtures/alert-dialog/polymorphic.svelte"
import { render } from "../../../../tests/render"

const ALERT_DIALOG_PARTS = ["popup", "title", "description"] as const

describeContract(
  { default: AlertDialogDefault, polymorphic: AlertDialogPolymorphic },
  ({ component }) => {
    it("Should apply design-system classes on wrapped alert-dialog parts", async () => {
      render(component)

      const trigger = page.getByTestId("trigger")
      const popup = page.getByTestId("popup")

      expect(popup.element().classList.contains("nds-dialog-popup")).toBe(true)
      expect(page.getByTestId("title").element().classList.contains("nds-dialog-title")).toBe(true)
      expect(
        page.getByTestId("description").element().classList.contains("nds-dialog-description"),
      ).toBe(true)

      await trigger.click()
      await expect.element(popup).toBeVisible()
      await page.getByTestId("cancel").click()
      await expect.element(popup).not.toBeVisible()
    })

    it("Should support class, style, --style-props, and @attach on every part", async () => {
      const attachments: AttachmentLog = {}
      const mounted = render(component, { attachments })

      await page.getByTestId("trigger").click()
      await expect.element(page.getByTestId("popup")).toBeVisible()

      ALERT_DIALOG_PARTS.forEach((part) => {
        expectSvelteApi(page.getByTestId(part).element(), part, attachments)
      })

      mounted.unmount()
      expectAttachmentsCleared(ALERT_DIALOG_PARTS, attachments)
    })
  },
)

it("Should render custom elements through render", () => {
  render(AlertDialogPolymorphic)

  expect(page.getByTestId("title").element().tagName).toBe("H2")
  expect(page.getByTestId("description").element().tagName).toBe("DIV")
})

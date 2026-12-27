import { expect, it } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../../tests/contract"
import DialogDefault from "../../../../tests/fixtures/dialog/default.svelte"
import DialogPolymorphic from "../../../../tests/fixtures/dialog/polymorphic.svelte"
import { render } from "../../../../tests/render"

const DIALOG_PARTS = ["popup", "title", "description"] as const

describeContract({ default: DialogDefault, polymorphic: DialogPolymorphic }, ({ component }) => {
  it("Should apply design-system classes on wrapped dialog parts", async () => {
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
    await page.getByTestId("close").click()
    await expect.element(popup).not.toBeVisible()
  })

  it("Should support class, style, --style-props, and @attach on every part", async () => {
    const attachments: AttachmentLog = {}
    const mounted = render(component, { attachments })

    await page.getByTestId("trigger").click()
    await expect.element(page.getByTestId("popup")).toBeVisible()

    DIALOG_PARTS.forEach((part) => {
      expectSvelteApi(page.getByTestId(part).element(), part, attachments)
    })

    mounted.unmount()
    expectAttachmentsCleared(DIALOG_PARTS, attachments)
  })
})

it("Should render custom elements through render", () => {
  render(DialogPolymorphic)

  expect(page.getByTestId("title").element().tagName).toBe("H2")
  expect(page.getByTestId("description").element().tagName).toBe("DIV")
})

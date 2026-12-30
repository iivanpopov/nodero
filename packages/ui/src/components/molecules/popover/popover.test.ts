import { expect, it } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../../tests/contract"
import PopoverDefault from "../../../../tests/fixtures/popover/default.svelte"
import PopoverPolymorphic from "../../../../tests/fixtures/popover/polymorphic.svelte"
import { render } from "../../../../tests/render"

const POPOVER_PARTS = ["popup", "title", "description"] as const

describeContract({ default: PopoverDefault, polymorphic: PopoverPolymorphic }, ({ component }) => {
  it("Should apply design-system classes on wrapped popover parts", async () => {
    render(component)

    const trigger = page.getByTestId("trigger")
    const popup = page.getByTestId("popup")

    expect(popup.element().classList.contains("nds-popover-popup")).toBe(true)
    expect(page.getByTestId("title").element().classList.contains("nds-popover-title")).toBe(true)
    expect(
      page.getByTestId("description").element().classList.contains("nds-popover-description"),
    ).toBe(true)

    await trigger.click()
    await expect.element(popup).toBeVisible()
    await trigger.click()
    await expect.element(popup).not.toBeVisible()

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

    POPOVER_PARTS.forEach((part) => {
      expectSvelteApi(page.getByTestId(part).element(), part, attachments)
    })

    mounted.unmount()
    expectAttachmentsCleared(POPOVER_PARTS, attachments)
  })
})

it("Should render custom elements through render", () => {
  render(PopoverPolymorphic)

  expect(page.getByTestId("popup").element().tagName).toBe("SECTION")
  expect(page.getByTestId("title").element().tagName).toBe("H3")
  expect(page.getByTestId("description").element().tagName).toBe("DIV")
})

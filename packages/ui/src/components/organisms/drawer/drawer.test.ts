import { expect, it } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../../tests/contract"
import DrawerDefault from "../../../../tests/fixtures/drawer/default.svelte"
import DrawerPolymorphic from "../../../../tests/fixtures/drawer/polymorphic.svelte"
import { render } from "../../../../tests/render"

describeContract({ default: DrawerDefault, polymorphic: DrawerPolymorphic }, ({ component }) => {
  it("Should apply design-system classes and sheet border", async () => {
    render(component)

    const trigger = page.getByTestId("trigger")
    const popup = page.getByTestId("popup").element() as HTMLDialogElement

    expect(popup.classList.contains("nds-drawer")).toBe(true)

    await trigger.click()
    await expect.poll(() => popup.open).toBe(true)
    const sheet = popup.querySelector<HTMLElement>('[data-slot="sheet"]')
    expect(sheet).not.toBeNull()
    if (sheet) {
      expect(getComputedStyle(sheet).borderInlineEndStyle).toBe("solid")
    }

    await page.getByTestId("close").click()
    await expect.poll(() => popup.open).toBe(false)
  })

  it("Should support class, style, --style-props, and @attach on popup", async () => {
    const attachments: AttachmentLog = {}
    const mounted = render(component, { attachments })

    await page.getByTestId("trigger").click()
    await expect
      .poll(() => (page.getByTestId("popup").element() as HTMLDialogElement).open)
      .toBe(true)

    expectSvelteApi(page.getByTestId("popup").element(), "popup", attachments)

    mounted.unmount()
    expectAttachmentsCleared(["popup"], attachments)
  })
})

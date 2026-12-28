import { expect, it } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../../tests/contract"
import CollapsibleDefault from "../../../../tests/fixtures/collapsible/default.svelte"
import CollapsiblePolymorphic from "../../../../tests/fixtures/collapsible/polymorphic.svelte"
import { render } from "../../../../tests/render"

describeContract(
  { default: CollapsibleDefault, polymorphic: CollapsiblePolymorphic },
  (variant) => {
    it("Should merge nds classes and toggle open state", async () => {
      render(variant.component)

      const root = page.getByTestId("root").element()
      const trigger = page.getByTestId("trigger").element()
      const content = page.getByTestId("content").element()

      expect(root.classList.contains("nds-collapsible")).toBe(true)
      expect(trigger.classList.contains("nds-collapsible-trigger")).toBe(true)
      expect(content.classList.contains("nds-collapsible-content")).toBe(true)

      await page.getByTestId("trigger").click()
      expect(Object.hasOwn(root.dataset, "open")).toBe(true)
    })

    it("Should support class, style, --style-props, and @attach on every part", () => {
      const attachments: AttachmentLog = {}
      const mounted = render(variant.component, { open: true, attachments })

      expectSvelteApi(page.getByTestId("root").element(), "root", attachments)
      expectSvelteApi(page.getByTestId("trigger").element(), "trigger", attachments)
      expectSvelteApi(page.getByTestId("content").element(), "content", attachments)

      mounted.unmount()
      expectAttachmentsCleared(["root", "trigger", "content"], attachments)
    })
  },
)

it("Should render custom element tag in polymorphic mode", () => {
  render(CollapsiblePolymorphic, { open: true })

  expect(page.getByTestId("content").element().tagName).toBe("SECTION")
})

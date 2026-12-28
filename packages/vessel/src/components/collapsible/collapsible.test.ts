import { expect, it } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../tests/contract"
import CollapsibleControlledReject from "../../../tests/fixtures/collapsible/controlled-reject.svelte"
import CollapsibleDefault from "../../../tests/fixtures/collapsible/default.svelte"
import CollapsiblePolymorphic from "../../../tests/fixtures/collapsible/polymorphic.svelte"
import { render } from "../../../tests/render"

describeContract(
  { default: CollapsibleDefault, polymorphic: CollapsiblePolymorphic },
  (variant) => {
    it("Should toggle open state on trigger click", async () => {
      render(variant.component)

      const root = page.getByTestId("root").element()
      const trigger = page.getByTestId("trigger")

      expect(Object.hasOwn(root.dataset, "open")).toBe(false)

      await trigger.click()
      expect(Object.hasOwn(root.dataset, "open")).toBe(true)

      await trigger.click()
      expect(Object.hasOwn(root.dataset, "open")).toBe(false)
    })

    it("Should block toggling when disabled", async () => {
      render(variant.component, { disabled: true })

      const root = page.getByTestId("root").element()
      const trigger = page.getByTestId("trigger")

      expect(trigger.element().getAttribute("aria-disabled")).toBe("true")
      await trigger.click()
      expect(Object.hasOwn(root.dataset, "open")).toBe(false)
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

it("Should keep details closed when controlled open rejects toggling", async () => {
  render(CollapsibleControlledReject)

  const root = page.getByTestId("root").element() as HTMLDetailsElement
  const trigger = page.getByTestId("trigger")

  await trigger.click()
  expect(root.open).toBe(false)
  expect(Object.hasOwn(root.dataset, "open")).toBe(false)
})

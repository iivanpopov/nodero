import { expect, it } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../../tests/contract"
import InputGroupDefault from "../../../../tests/fixtures/input-group/default.svelte"
import InputGroupPolymorphic from "../../../../tests/fixtures/input-group/polymorphic.svelte"
import { render } from "../../../../tests/render"

const INPUT_GROUP_PARTS = ["group", "addon", "control", "text"] as const

describeContract(
  { default: InputGroupDefault, polymorphic: InputGroupPolymorphic },
  ({ component }) => {
    it("Should expose group semantics, nds classes, and allow typing", async () => {
      render(component)

      const group = page.getByTestId("group").element()
      const addon = page.getByTestId("addon").element()
      const control = page.getByTestId("control").element() as HTMLInputElement
      const text = page.getByTestId("text").element() as HTMLElement

      expect(group.getAttribute("role")).toBe("group")
      expect(group.classList.contains("nds-input-group")).toBe(true)
      expect(addon.classList.contains("nds-input-group-addon")).toBe(true)
      expect(control.classList.contains("nds-input-group-control")).toBe(true)
      expect(text.classList.contains("nds-input-group-text")).toBe(true)
      expect(Object.hasOwn(text.dataset, "mono")).toBe(true)
      expect(Object.hasOwn(text.dataset, "selectable")).toBe(true)

      await page.getByTestId("control").click()
      await userEvent.keyboard("nodero")
      expect(control.value).toBe("nodero")
    })

    it("Should reflect invalid and disabled states on the group root", () => {
      render(component, { invalid: true, disabled: true })

      const group = page.getByTestId("group").element() as HTMLElement
      expect(Object.hasOwn(group.dataset, "invalid")).toBe(true)
      expect(Object.hasOwn(group.dataset, "disabled")).toBe(true)
    })

    it("Should support class, style, --style-props, and @attach on every part", () => {
      const attachments: AttachmentLog = {}
      const mounted = render(component, { attachments })

      INPUT_GROUP_PARTS.forEach((part) => {
        expectSvelteApi(page.getByTestId(part).element(), part, attachments)
      })

      mounted.unmount()
      expectAttachmentsCleared(INPUT_GROUP_PARTS, attachments)
    })
  },
)

it("Should render custom elements through render", () => {
  render(InputGroupPolymorphic)

  expect(page.getByTestId("group").element().tagName).toBe("SECTION")
  expect(page.getByTestId("addon").element().tagName).toBe("SPAN")
  expect(page.getByTestId("text").element().tagName).toBe("CODE")
})

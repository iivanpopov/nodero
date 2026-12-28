import { expect, it } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../../tests/contract"
import ColorPickerDefault from "../../../../tests/fixtures/color-picker/default.svelte"
import ColorPickerPolymorphic from "../../../../tests/fixtures/color-picker/polymorphic.svelte"
import { render } from "../../../../tests/render"

describeContract(
  { default: ColorPickerDefault, polymorphic: ColorPickerPolymorphic },
  (variant) => {
    it("Should merge nds classes and update value from swatch", async () => {
      render(variant.component)

      expect(page.getByTestId("root").element().classList.contains("nds-color-picker")).toBe(true)
      expect(page.getByTestId("area").element().classList.contains("nds-color-picker-area")).toBe(
        true,
      )
      expect(page.getByTestId("hue").element().classList.contains("nds-color-picker-hue")).toBe(
        true,
      )
      expect(page.getByTestId("input").element().classList.contains("nds-color-picker-input")).toBe(
        true,
      )
      expect(
        page.getByTestId("swatch-red").element().classList.contains("nds-color-picker-swatch"),
      ).toBe(true)

      await page.getByTestId("swatch-red").click()
      expect((page.getByTestId("root").element() as HTMLElement).dataset.value).toBe("#f26569")
    })

    it("Should support class, style, --style-props, and @attach on every part", () => {
      const attachments: AttachmentLog = {}
      const mounted = render(variant.component, { attachments })

      const parts = ["root", "area", "hue", "input", "swatch-red"]
      for (const part of parts) {
        expectSvelteApi(page.getByTestId(part).element(), part, attachments)
      }

      mounted.unmount()
      expectAttachmentsCleared(parts, attachments)
    })
  },
)

it("Should render custom element tags in polymorphic mode", () => {
  render(ColorPickerPolymorphic)

  expect(page.getByTestId("root").element().tagName).toBe("SECTION")
  expect(page.getByTestId("swatch-red").element().tagName).toBe("DIV")
})

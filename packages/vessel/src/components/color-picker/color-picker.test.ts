import { expect, it, vi } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../tests/contract"
import ColorPickerDefault from "../../../tests/fixtures/color-picker/default.svelte"
import ColorPickerPolymorphic from "../../../tests/fixtures/color-picker/polymorphic.svelte"
import { render } from "../../../tests/render"
import { hexToHsv, hsvToHex, normalizeHex, parseCssColorToHex } from "./color"

describeContract(
  { default: ColorPickerDefault, polymorphic: ColorPickerPolymorphic },
  (variant) => {
    it("Should update value via swatch, hex input, hue slider, and area keyboard", async () => {
      const onValueChange = vi.fn()
      render(variant.component, { value: "#34d59a", onValueChange })

      const root = page.getByTestId("root").element() as HTMLElement
      const input = page.getByTestId("input")
      const area = page.getByTestId("area")
      const hue = page.getByTestId("hue").element() as HTMLInputElement
      const swatchRed = page.getByTestId("swatch-red")

      expect(root.dataset.value).toBe("#34d59a")
      expect((input.element() as HTMLInputElement).value).toBe("#34d59a")

      await swatchRed.click()
      expect(root.dataset.value).toBe("#f26569")
      expect(swatchRed.element().getAttribute("aria-pressed")).toBe("true")
      expect(onValueChange).toHaveBeenCalledWith("#f26569")

      await input.fill("#7dd3fc")
      expect(root.dataset.value).toBe("#7dd3fc")

      await input.fill("invalid")
      expect(input.element().getAttribute("aria-invalid")).toBe("true")
      await userEvent.tab()
      expect((input.element() as HTMLInputElement).value).toBe("#7dd3fc")

      hue.value = "120"
      hue.dispatchEvent(new Event("input", { bubbles: true }))
      await expect.poll(() => root.dataset.value).not.toBe("#7dd3fc")

      ;(area.element() as HTMLElement).focus()
      const beforeArea = root.dataset.value
      await userEvent.keyboard("{Shift>}{ArrowLeft}{/Shift}")
      await expect.poll(() => root.dataset.value).not.toBe(beforeArea)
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
  expect(page.getByTestId("area").element().tagName).toBe("SPAN")
  expect(page.getByTestId("swatch-red").element().tagName).toBe("DIV")
  expect(page.getByTestId("swatch-red").element().hasAttribute("type")).toBe(false)
})

it("Should convert between hex, css colors, and hsv cleanly", () => {
  expect(normalizeHex("abc")).toBe("#aabbcc")
  expect(normalizeHex("#34D59A")).toBe("#34d59a")
  expect(normalizeHex("nope")).toBeNull()
  expect(parseCssColorToHex("rgb(52, 213, 154)")).toBe("#34d59a")
  expect(parseCssColorToHex("rgb(242 101 105)")).toBe("#f26569")
  expect(parseCssColorToHex("rgba(52, 213, 154, 0.8)")).toBe("#34d59a")
  expect(parseCssColorToHex("hsl(0 100% 50%)")).toBe("#ff0000")
  expect(parseCssColorToHex("rebeccapurple")).toBe("#663399")
  expect(parseCssColorToHex("transparent")).toBeNull()
  expect(parseCssColorToHex("var(--brand)")).toBeNull()
  expect(parseCssColorToHex("not-a-color")).toBeNull()
  const hsv = hexToHsv("#34d59a")
  if (!hsv) throw new Error("Expected valid HSV color")
  expect(hsvToHex(hsv)).toBe("#34d59a")
})

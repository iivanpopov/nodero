import { expect, it } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
  resolveToken,
} from "../../../../tests/contract"
import TypographyDefault from "../../../../tests/fixtures/typography/default.svelte"
import TypographyPolymorphic from "../../../../tests/fixtures/typography/polymorphic.svelte"
import { render } from "../../../../tests/render"

describeContract(
  { default: TypographyDefault, polymorphic: TypographyPolymorphic },
  ({ component }) => {
    it.each([
      ["title", "--typography-xl", "500", "--foreground"],
      ["heading", "--typography-lg", "500", "--foreground"],
      ["body", "--typography-md", "500", "--foreground"],
      ["description", "--typography-md", "500", "--muted-foreground"],
      ["caption", "--typography-sm", "400", "--muted-foreground"],
    ] as const)("Should apply %s typography tokens", (variant, size, weight, color) => {
      render(component, { variant })

      const el = page.getByTestId("typography").element()
      const style = getComputedStyle(el)
      expect(el.classList.contains("nds-typography")).toBe(true)
      expect(style.fontSize).toBe(resolveToken("fontSize", size))
      expect(style.fontWeight).toBe(weight)
      expect(style.color).toBe(resolveToken("color", color))
    })

    it("Should support class, style, --style-props, and @attach", () => {
      const attachments: AttachmentLog = {}
      const mounted = render(component, { attachments })

      expectSvelteApi(page.getByTestId("typography").element(), "typography", attachments)

      mounted.unmount()
      expectAttachmentsCleared(["typography"], attachments)
    })
  },
)

it("Should render custom element through render", () => {
  render(TypographyPolymorphic)

  expect(page.getByTestId("typography").element().tagName).toBe("H1")
})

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
    it("Should apply variant and muted tokens", () => {
      const titleSize = resolveToken("fontSize", "--typography-xl")
      const mutedColor = resolveToken("color", "--muted-foreground")
      render(component, { variant: "title", muted: true })

      const el = page.getByTestId("typography").element()
      expect(el.classList.contains("nds-typography")).toBe(true)
      expect(getComputedStyle(el).fontSize).toBe(titleSize)
      expect(getComputedStyle(el).color).toBe(mutedColor)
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

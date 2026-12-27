import { expect, it, vi } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../../tests/contract"
import IconButtonDefault from "../../../../tests/fixtures/icon-button/default.svelte"
import IconButtonPolymorphic from "../../../../tests/fixtures/icon-button/polymorphic.svelte"
import { render } from "../../../../tests/render"

const BUTTON_TEST_ID = "icon-button"

describeContract(
  { default: IconButtonDefault, polymorphic: IconButtonPolymorphic },
  ({ component }) => {
    it("Should apply icon-button class and block activation when aria-disabled", () => {
      const onClick = vi.fn()
      render(component, { ariaDisabled: true, onClick })

      const control = page.getByTestId(BUTTON_TEST_ID).element() as HTMLElement
      expect(control.classList.contains("nds-icon-button")).toBe(true)
      control.click()
      expect(onClick).not.toHaveBeenCalled()
    })

    it("Should support class, style, --style-props, and @attach", () => {
      const attachments: AttachmentLog = {}
      const mounted = render(component, { attachments })

      expectSvelteApi(page.getByTestId(BUTTON_TEST_ID).element(), "icon-button", attachments)

      mounted.unmount()
      expectAttachmentsCleared(["icon-button"], attachments)
    })
  },
)

it("Should render custom element without type=button through render", () => {
  render(IconButtonPolymorphic)

  const link = page.getByTestId(BUTTON_TEST_ID).element()
  expect(link.tagName).toBe("A")
  expect(link.getAttribute("type")).toBeNull()
})

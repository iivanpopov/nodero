import { expect, it, vi } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../../tests/contract"
import CopyButtonDefault from "../../../../tests/fixtures/copy-button/default.svelte"
import CopyButtonPolymorphic from "../../../../tests/fixtures/copy-button/polymorphic.svelte"
import { render } from "../../../../tests/render"

describeContract(
  { default: CopyButtonDefault, polymorphic: CopyButtonPolymorphic },
  ({ component }) => {
    it("Should copy value to clipboard and announce Copied", async () => {
      const writeText = vi.fn(() => Promise.resolve())
      Object.defineProperty(navigator, "clipboard", {
        configurable: true,
        value: { writeText },
      })

      render(component, { value: "ndr_secret_123" })

      const control = page.getByTestId("copy")
      await control.click()

      expect(writeText).toHaveBeenCalledWith("ndr_secret_123")
      await expect
        .poll(() => Object.hasOwn((control.element() as HTMLElement).dataset, "copied"))
        .toBe(true)
      await expect.poll(() => page.getByRole("status").element().textContent?.trim()).toBe("Copied")
    })

    it("Should show failure state when clipboard write rejects", async () => {
      const writeText = vi.fn().mockRejectedValue(new Error("denied"))
      Object.defineProperty(navigator, "clipboard", {
        configurable: true,
        value: { writeText },
      })

      render(component, { value: "ndr_secret_123" })

      const control = page.getByTestId("copy")
      await control.click()

      await expect
        .poll(() => Object.hasOwn((control.element() as HTMLElement).dataset, "failed"))
        .toBe(true)
      await expect
        .poll(() => page.getByRole("status").element().textContent?.trim())
        .toBe("Copy failed")
    })

    it("Should keep tip text and failed state visible until exit transition finishes", async () => {
      const writeText = vi.fn().mockRejectedValue(new Error("denied"))
      Object.defineProperty(navigator, "clipboard", {
        configurable: true,
        value: { writeText },
      })

      render(component, { value: "ndr_secret_123", timeout: 200 })

      const control = page.getByTestId("copy")
      await control.click()

      await expect
        .poll(() => page.getByRole("status").element().textContent?.trim())
        .toBe("Copy failed")
      const tip = page.getByRole("status").element() as HTMLElement
      expect(Object.hasOwn(tip.dataset, "open")).toBe(true)
      expect(Object.hasOwn(tip.dataset, "failed")).toBe(true)

      const exitTransition = new Promise<{
        text: string
        failed: boolean
        animations: number
      }>((resolve) => {
        const onTransitionStart = (event: TransitionEvent) => {
          if (event.target !== tip || Object.hasOwn(tip.dataset, "open")) return
          tip.removeEventListener("transitionstart", onTransitionStart)
          resolve({
            text: tip.textContent?.trim() ?? "",
            failed: Object.hasOwn(tip.dataset, "failed"),
            animations: tip.getAnimations().length,
          })
        }
        tip.addEventListener("transitionstart", onTransitionStart)
      })

      await expect.poll(() => Object.hasOwn(tip.dataset, "open")).toBe(false)
      const exit = await exitTransition
      expect(exit.text).toBe("Copy failed")
      expect(exit.failed).toBe(true)
      expect(exit.animations).toBeGreaterThan(0)
    })

    it("Should block copy when aria-disabled", () => {
      const writeText = vi.fn(() => Promise.resolve())
      Object.defineProperty(navigator, "clipboard", {
        configurable: true,
        value: { writeText },
      })

      render(component, { value: "ndr_secret_123", ariaDisabled: true })

      const control = page.getByTestId("copy").element() as HTMLElement
      control.click()
      expect(writeText).not.toHaveBeenCalled()
    })

    it("Should support class, style, --style-props, and @attach", () => {
      const attachments: AttachmentLog = {}
      const mounted = render(component, { attachments })
      const control = page.getByTestId("copy").element()

      expect(control.classList.contains("nds-copy-button")).toBe(true)
      expectSvelteApi(control, "copy", attachments)

      mounted.unmount()
      expectAttachmentsCleared(["copy"], attachments)
    })
  },
)

it("Should render custom element without type=button through render", () => {
  render(CopyButtonPolymorphic)

  const link = page.getByTestId("copy").element()
  expect(link.tagName).toBe("A")
  expect(link.getAttribute("type")).toBeNull()
})

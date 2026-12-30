import { expect, it } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import { expectAttachmentsCleared, expectSvelteApi, resolveToken } from "../../../../tests/contract"
import CodeDefault from "../../../../tests/fixtures/code/default.svelte"
import { render } from "../../../../tests/render"

it("Should render default inline code pill with shared tokens", () => {
  const labelColor = resolveToken("color", "--label-foreground")
  render(CodeDefault, {})
  const el = page.getByTestId("code").element()

  expect(el.tagName).toBe("CODE")
  expect(el.classList.contains("nds-code")).toBe(true)
  expect(getComputedStyle(el).color).toBe(labelColor)
  expect(getComputedStyle(el).fontSize).toBe("12px")
  expect(getComputedStyle(el).padding).toBe("2px 6px")
})

it("Should apply muted variant without changing layout tokens", () => {
  const mutedColor = resolveToken("color", "--muted-foreground")
  render(CodeDefault, { variant: "muted" })
  const el = page.getByTestId("code").element() as HTMLElement

  expect(el.dataset.variant).toBe("muted")
  expect(getComputedStyle(el).color).toBe(mutedColor)
  expect(getComputedStyle(el).fontSize).toBe("12px")
  expect(getComputedStyle(el).padding).toBe("2px 6px")
})

it("Should support class, style, --style-props, and @attach", () => {
  const attachments: AttachmentLog = {}
  const mounted = render(CodeDefault, { attachments })

  expectSvelteApi(page.getByTestId("code").element(), "code", attachments)

  mounted.unmount()
  expectAttachmentsCleared(["code"], attachments)
})

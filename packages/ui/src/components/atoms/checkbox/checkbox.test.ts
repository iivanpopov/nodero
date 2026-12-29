import { expect, it } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import { expectAttachmentsCleared, expectSvelteApi } from "../../../../tests/contract"
import CheckboxDefault from "../../../../tests/fixtures/checkbox/default.svelte"
import { render } from "../../../../tests/render"

it("Should apply nds-checkbox class and animate checked and indeterminate states", async () => {
  render(CheckboxDefault, { checked: "indeterminate" })

  const input = page.getByTestId("checkbox").element() as HTMLInputElement
  expect(input.classList.contains("nds-checkbox")).toBe(true)
  expect(input.indeterminate).toBe(true)
  expect(input.matches(":indeterminate")).toBe(true)

  await page.getByTestId("checkbox").click()
  expect(input.indeterminate).toBe(false)
  expect(input.checked).toBe(true)
})

it("Should support class, style, --style-props, and @attach", () => {
  const attachments: AttachmentLog = {}
  const mounted = render(CheckboxDefault, { attachments })

  expectSvelteApi(page.getByTestId("checkbox").element(), "checkbox", attachments)

  mounted.unmount()
  expectAttachmentsCleared(["checkbox"], attachments)
})

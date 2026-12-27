import { expect, it, vi } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../tests/contract"
import { expectAttachmentsCleared, expectSvelteApi } from "../../../tests/contract"
import SwitchDefault from "../../../tests/fixtures/switch/default.svelte"
import { render } from "../../../tests/render"

it("Should toggle checked state on click and Space key", async () => {
  const onChange = vi.fn()
  render(SwitchDefault, { onChange })

  const toggle = page.getByRole("switch", { name: "Disable animations" })
  const input = toggle.element() as HTMLInputElement

  expect(input.checked).toBe(false)

  await toggle.click()
  expect(input.checked).toBe(true)
  expect(onChange).toHaveBeenCalledTimes(1)

  await userEvent.keyboard(" ")
  expect(input.checked).toBe(false)
  expect(onChange).toHaveBeenCalledTimes(2)
})

it("Should ignore click and keyboard activation when aria-disabled", async () => {
  const onChange = vi.fn()
  render(SwitchDefault, { ariaDisabled: true, onChange })

  const toggle = page.getByRole("switch", { name: "Disable animations" })
  const input = toggle.element() as HTMLInputElement

  input.click()
  input.focus()
  await userEvent.keyboard(" ")
  expect(input.checked).toBe(false)
  expect(onChange).not.toHaveBeenCalled()
})

it("Should support class, style, --style-props, and @attach", () => {
  const attachments: AttachmentLog = {}
  const mounted = render(SwitchDefault, { attachments })

  expectSvelteApi(page.getByTestId("switch").element(), "switch", attachments)

  mounted.unmount()
  expectAttachmentsCleared(["switch"], attachments)
})

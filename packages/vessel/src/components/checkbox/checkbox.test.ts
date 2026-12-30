import { expect, it, vi } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../tests/contract"
import { expectAttachmentsCleared, expectSvelteApi } from "../../../tests/contract"
import CheckboxDefault from "../../../tests/fixtures/checkbox/default.svelte"
import { render } from "../../../tests/render"

it("Should toggle checked state on click and Space key", async () => {
  const onChange = vi.fn()
  render(CheckboxDefault, { onChange })

  const box = page.getByRole("checkbox", { name: "Enable rule group" })
  const input = box.element() as HTMLInputElement

  expect(input.checked).toBe(false)
  expect(input.indeterminate).toBe(false)

  await box.click()
  expect(input.checked).toBe(true)
  expect(onChange).toHaveBeenCalledTimes(1)

  await userEvent.keyboard(" ")
  expect(input.checked).toBe(false)
  expect(onChange).toHaveBeenCalledTimes(2)
})

it("Should reflect indeterminate state and clear it when clicked", async () => {
  render(CheckboxDefault, { checked: "indeterminate" })

  const box = page.getByRole("checkbox", { name: "Enable rule group" })
  const input = box.element() as HTMLInputElement

  expect(input.indeterminate).toBe(true)

  await box.click()
  expect(input.indeterminate).toBe(false)
  expect(input.checked).toBe(true)
})

it("Should ignore click and keyboard activation when aria-disabled", async () => {
  const onChange = vi.fn()
  render(CheckboxDefault, { ariaDisabled: true, checked: "indeterminate", onChange })

  const box = page.getByRole("checkbox", { name: "Enable rule group" })
  const input = box.element() as HTMLInputElement

  input.click()
  input.focus()
  await userEvent.keyboard(" ")
  expect(input.checked).toBe(false)
  expect(input.indeterminate).toBe(true)
  expect(onChange).not.toHaveBeenCalled()
})

it("Should support class, style, --style-props, and @attach", () => {
  const attachments: AttachmentLog = {}
  const mounted = render(CheckboxDefault, { attachments })

  expectSvelteApi(page.getByTestId("checkbox").element(), "checkbox", attachments)

  mounted.unmount()
  expectAttachmentsCleared(["checkbox"], attachments)
})

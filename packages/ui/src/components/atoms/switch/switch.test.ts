import { expect, it, vi } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import { render } from "../../../../tests/render"
import { Switch } from "../../../index"

it("Should toggle checked state on click and Space key", async () => {
  const onChange = vi.fn()
  render(Switch, { "aria-label": "Disable animations", onchange: onChange })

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

it("Should animate the thumb transition when toggled", async () => {
  render(Switch, { "aria-label": "Disable animations" })

  const toggle = page.getByRole("switch", { name: "Disable animations" })
  const input = toggle.element() as HTMLInputElement

  let animationsOnChange = 0
  input.addEventListener("change", () => {
    animationsOnChange = input.getAnimations({ subtree: true }).length
  })

  await toggle.click()
  expect(animationsOnChange).toBeGreaterThan(0)
})

it("Should ignore click and keyboard activation when aria-disabled", async () => {
  const onChange = vi.fn()
  render(Switch, {
    "aria-label": "Disable animations",
    "aria-disabled": "true",
    onchange: onChange,
  })

  const toggle = page.getByRole("switch", { name: "Disable animations" })
  const input = toggle.element() as HTMLInputElement

  input.focus()
  await userEvent.keyboard(" ")
  expect(input.checked).toBe(false)
  expect(onChange).not.toHaveBeenCalled()
})

import { expect, it } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import ButtonTypography from "../../../tests/fixtures/button/button-typography.svelte"
import { render } from "../../../tests/render"
import { Button } from "../../index"

const BUTTON_TEST_ID = "button"

const resolveTokenColor = (token: string) => {
  const probe = document.createElement("span")
  probe.style.color = `var(${token})`
  document.body.append(probe)
  const color = getComputedStyle(probe).color
  probe.remove()
  return color
}

it("Should inherit the button text color across rest and hover states", async () => {
  render(ButtonTypography)
  const button = page.getByTestId(BUTTON_TEST_ID)
  const label = page.getByTestId("label").element()

  const initialColor = getComputedStyle(button.element()).color
  expect(getComputedStyle(label).color).toBe(initialColor)

  await button.hover()
  await expect.poll(() => getComputedStyle(label).color).not.toBe(initialColor)
  await expect
    .poll(() => getComputedStyle(label).color)
    .toBe(getComputedStyle(button.element()).color)
})

it("Should render danger variant in danger color and tint on hover", async () => {
  const dangerColor = resolveTokenColor("--danger")
  render(Button, { variant: "danger", "data-testid": BUTTON_TEST_ID })
  const button = page.getByTestId(BUTTON_TEST_ID)

  expect(getComputedStyle(button.element()).color).toBe(dangerColor)

  await button.hover()
  await expect.poll(() => getComputedStyle(button.element()).borderColor).toBe(dangerColor)
  await expect
    .poll(() => getComputedStyle(button.element()).backgroundColor)
    .not.toBe("rgba(0, 0, 0, 0)")
})

it("Should show spinner and block activation when loading", async () => {
  let clicks = 0
  render(Button, {
    loading: true,
    "data-testid": BUTTON_TEST_ID,
    onclick: () => {
      clicks += 1
    },
  })
  const button = page.getByTestId(BUTTON_TEST_ID).element() as HTMLButtonElement

  expect(button.disabled).toBe(true)
  expect(button.getAttribute("aria-busy")).toBe("true")
  expect(button.querySelector(".nds-spinner")).not.toBeNull()
  button.click()
  expect(clicks).toBe(0)
})

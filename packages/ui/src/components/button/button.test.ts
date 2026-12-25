import { expect, it } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import ButtonTypography from "../../../tests/fixtures/button/button-typography.svelte"
import { render } from "../../../tests/render"

it("Should inherit the button text color across rest and hover states", async () => {
  render(ButtonTypography)
  const button = page.getByTestId("button")
  const label = page.getByTestId("label").element()

  const initialColor = getComputedStyle(button.element()).color
  expect(getComputedStyle(label).color).toBe(initialColor)

  await button.hover()
  await expect.poll(() => getComputedStyle(label).color).not.toBe(initialColor)
  await expect
    .poll(() => getComputedStyle(label).color)
    .toBe(getComputedStyle(button.element()).color)
})

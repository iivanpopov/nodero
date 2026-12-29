import { expect, it, vi } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
  resolveToken,
} from "../../../../tests/contract"
import ButtonTypography from "../../../../tests/fixtures/button/button-typography.svelte"
import ButtonDefault from "../../../../tests/fixtures/button/default.svelte"
import ButtonPolymorphic from "../../../../tests/fixtures/button/polymorphic.svelte"
import { render } from "../../../../tests/render"

const BUTTON_TEST_ID = "button"

describeContract({ default: ButtonDefault, polymorphic: ButtonPolymorphic }, ({ component }) => {
  it("Should render primary variant with brand-surface background and light foreground", () => {
    const brandSurfaceColor = resolveToken("color", "--brand-surface")
    const foregroundColor = resolveToken("color", "--foreground")
    render(component, { variant: "primary" })
    const button = page.getByTestId(BUTTON_TEST_ID).element()

    expect(button.classList.contains("nds-button")).toBe(true)
    expect(getComputedStyle(button).backgroundColor).toBe(brandSurfaceColor)
    expect(getComputedStyle(button).color).toBe(foregroundColor)
  })

  it("Should render danger variant in danger color and tint on hover", async () => {
    const dangerColor = resolveToken("color", "--danger")
    render(component, { variant: "danger" })
    const button = page.getByTestId(BUTTON_TEST_ID)

    expect(getComputedStyle(button.element()).color).toBe(dangerColor)

    await button.hover()
    await expect.poll(() => getComputedStyle(button.element()).borderColor).toBe(dangerColor)
    await expect
      .poll(() => getComputedStyle(button.element()).backgroundColor)
      .not.toBe("rgba(0, 0, 0, 0)")
  })

  it("Should support class, style, --style-props, and @attach", () => {
    const attachments: AttachmentLog = {}
    const mounted = render(component, { attachments })

    expectSvelteApi(page.getByTestId(BUTTON_TEST_ID).element(), "button", attachments)

    mounted.unmount()
    expectAttachmentsCleared(["button"], attachments)
  })
})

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

it("Should render custom element without type=button and preserve disabled guard", () => {
  const onClick = vi.fn()
  render(ButtonPolymorphic, { ariaDisabled: true, onClick })

  const link = page.getByTestId(BUTTON_TEST_ID).element() as HTMLAnchorElement
  expect(link.tagName).toBe("A")
  expect(link.getAttribute("type")).toBeNull()
  link.click()
  expect(onClick).not.toHaveBeenCalled()
})

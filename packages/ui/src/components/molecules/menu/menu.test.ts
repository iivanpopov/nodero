import { expect, it } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
  resolveToken,
} from "../../../../tests/contract"
import MenuDefault from "../../../../tests/fixtures/menu/default.svelte"
import MenuPolymorphic from "../../../../tests/fixtures/menu/polymorphic.svelte"
import { render } from "../../../../tests/render"

const MENU_PARTS = ["popup", "label", "separator", "settings"] as const

describeContract({ default: MenuDefault, polymorphic: MenuPolymorphic }, ({ component }) => {
  it("Should render danger menu items in danger color and tint on hover", async () => {
    const dangerColor = resolveToken("color", "--danger")
    render(component)

    await page.getByTestId("trigger").click()
    const logout = page.getByTestId("logout")
    await expect.element(logout).toBeVisible()

    expect(page.getByTestId("popup").element().classList.contains("nds-menu-popup")).toBe(true)
    expect(page.getByTestId("label").element().classList.contains("nds-menu-label")).toBe(true)
    expect(page.getByTestId("separator").element().classList.contains("nds-menu-separator")).toBe(
      true,
    )
    expect(page.getByTestId("settings").element().classList.contains("nds-menu-item")).toBe(true)
    expect(getComputedStyle(logout.element()).color).toBe(dangerColor)

    await logout.hover()
    await expect
      .poll(() => getComputedStyle(logout.element()).backgroundColor)
      .not.toBe("rgba(0, 0, 0, 0)")
  })

  it("Should support class, style, --style-props, and @attach on every part", async () => {
    const attachments: AttachmentLog = {}
    const mounted = render(component, { attachments })

    await page.getByTestId("trigger").click()
    await expect.element(page.getByTestId("popup")).toBeVisible()

    MENU_PARTS.forEach((part) => {
      expectSvelteApi(page.getByTestId(part).element(), part, attachments)
    })

    mounted.unmount()
    expectAttachmentsCleared(MENU_PARTS, attachments)
  })
})

it("Should render custom elements through render", async () => {
  render(MenuPolymorphic)

  await page.getByTestId("trigger").click()
  expect(page.getByTestId("popup").element().tagName).toBe("SECTION")
  expect(page.getByTestId("settings").element().tagName).toBe("A")
})

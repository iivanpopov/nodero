import { expect, it, vi } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../tests/contract"
import MenuDefault from "../../../tests/fixtures/menu/default.svelte"
import MenuPolymorphic from "../../../tests/fixtures/menu/polymorphic.svelte"
import { render } from "../../../tests/render"

describeContract({ default: MenuDefault, polymorphic: MenuPolymorphic }, ({ component }) => {
  it("Should expose menu semantics and toggle open state", async () => {
    render(component)
    const trigger = page.getByTestId("trigger")
    const popup = page.getByTestId("popup")

    expect(trigger.element().getAttribute("aria-haspopup")).toBe("menu")
    expect(trigger.element().getAttribute("aria-expanded")).toBe("false")
    await expect.element(popup).not.toBeVisible()

    await trigger.click()
    await expect.element(popup).toBeVisible()
    expect(trigger.element().getAttribute("aria-expanded")).toBe("true")
    expect(popup.element().getAttribute("role")).toBe("menu")
    expect(popup.element().getAttribute("aria-labelledby")).toBe(trigger.element().id)
    expect(page.getByTestId("separator").element().getAttribute("aria-hidden")).toBe("true")
    expect(page.getByTestId("logout").element().getAttribute("role")).toBe("menuitem")

    await userEvent.keyboard("{Escape}")
    await expect.element(popup).not.toBeVisible()
    expect(trigger.element().getAttribute("aria-expanded")).toBe("false")

    await trigger.click()
    await expect.element(popup).toBeVisible()

    await userEvent.click(document.body, { position: { x: 4, y: 4 } })
    await expect.element(popup).not.toBeVisible()
  })

  it("Should keep focus on trigger on pointer open and enter first item on keyboard open", async () => {
    render(component)
    const trigger = page.getByTestId("trigger")
    const popup = page.getByTestId("popup")
    const settings = page.getByTestId("settings").element()

    await trigger.click()
    await expect.element(popup).toBeVisible()
    expect(document.activeElement).toBe(trigger.element())

    await userEvent.keyboard("{Escape}")
    await expect.element(popup).not.toBeVisible()

    await userEvent.keyboard("{ArrowDown}")
    await expect.element(popup).toBeVisible()
    expect(document.activeElement).toBe(settings)
  })

  it("Should move focus across enabled menu items with arrow, Home, and End keys", async () => {
    render(component)
    const trigger = page.getByTestId("trigger")
    const popup = page.getByTestId("popup")
    const settings = page.getByTestId("settings").element()
    const logout = page.getByTestId("logout").element()

    await trigger.click()
    await expect.element(popup).toBeVisible()

    await userEvent.keyboard("{ArrowDown}")
    expect(document.activeElement).toBe(settings)

    await userEvent.keyboard("{ArrowDown}")
    expect(document.activeElement).toBe(logout)

    await userEvent.keyboard("{ArrowDown}")
    expect(document.activeElement).toBe(settings)

    await userEvent.keyboard("{ArrowUp}")
    expect(document.activeElement).toBe(logout)

    await userEvent.keyboard("{Home}")
    expect(document.activeElement).toBe(settings)

    await userEvent.keyboard("{End}")
    expect(document.activeElement).toBe(logout)
  })

  it("Should invoke item click handler and close the menu", async () => {
    const onLogout = vi.fn()
    render(component, { onLogout })

    await page.getByTestId("trigger").click()
    const logout = page.getByTestId("logout")
    await expect.element(logout).toBeVisible()

    await logout.click()
    expect(onLogout).toHaveBeenCalledTimes(1)
    await expect.element(page.getByTestId("popup")).not.toBeVisible()
  })

  it("Should support class, style, --style-props, and @attach on every part", async () => {
    const attachments: AttachmentLog = {}
    const mounted = render(component, { attachments })

    await page.getByTestId("trigger").click()
    await expect.element(page.getByTestId("popup")).toBeVisible()

    const parts = [
      ["trigger", "trigger"],
      ["popup", "popup"],
      ["label", "label"],
      ["separator", "separator"],
      ["settings", "item"],
    ] as const

    parts.forEach(([testId, part]) => {
      expectSvelteApi(page.getByTestId(testId).element(), part, attachments)
    })

    mounted.unmount()
    expectAttachmentsCleared(
      parts.map(([, part]) => part),
      attachments,
    )
  })
})

it("Should render custom elements through render", async () => {
  render(MenuPolymorphic)

  await page.getByTestId("trigger").click()
  expect(page.getByTestId("popup").element().tagName).toBe("SECTION")
  expect(page.getByTestId("label").element().tagName).toBe("P")
  expect(page.getByTestId("separator").element().tagName).toBe("DIV")
  expect(page.getByTestId("settings").element().tagName).toBe("A")
})

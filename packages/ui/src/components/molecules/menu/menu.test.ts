import { expect, it, vi } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import MenuBasic from "../../../../tests/fixtures/menu/menu-basic.svelte"
import { render } from "../../../../tests/render"

it("Should expose menu semantics and toggle open state", async () => {
  render(MenuBasic)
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
  expect(page.getByTestId("separator").element().tagName).toBe("HR")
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
  render(MenuBasic)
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
  render(MenuBasic)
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

const resolveTokenColor = (token: string) => {
  const probe = document.createElement("span")
  probe.style.color = `var(${token})`
  document.body.append(probe)
  const color = getComputedStyle(probe).color
  probe.remove()
  return color
}

it("Should invoke the item click handler and render danger items in danger color", async () => {
  const onLogout = vi.fn()
  const dangerColor = resolveTokenColor("--danger")
  render(MenuBasic, { onLogout })

  await page.getByTestId("trigger").click()
  const logout = page.getByTestId("logout")
  await expect.element(logout).toBeVisible()

  expect(getComputedStyle(logout.element()).color).toBe(dangerColor)

  await logout.hover()
  await expect
    .poll(() => getComputedStyle(logout.element()).backgroundColor)
    .not.toBe("rgba(0, 0, 0, 0)")

  await logout.click()
  expect(onLogout).toHaveBeenCalledTimes(1)
  await expect.element(page.getByTestId("popup")).not.toBeVisible()
})

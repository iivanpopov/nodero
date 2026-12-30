import { expect, it } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../tests/contract"
import TooltipDefault from "../../../tests/fixtures/tooltip/default.svelte"
import TooltipDialog from "../../../tests/fixtures/tooltip/dialog.svelte"
import TooltipMenu from "../../../tests/fixtures/tooltip/menu.svelte"
import TooltipPolymorphic from "../../../tests/fixtures/tooltip/polymorphic.svelte"
import TooltipUnmount from "../../../tests/fixtures/tooltip/unmount.svelte"
import { render } from "../../../tests/render"

describeContract({ default: TooltipDefault, polymorphic: TooltipPolymorphic }, (variant) => {
  it("Should open natively anchored at first trigger and re-anchor to second trigger", async () => {
    await userEvent.hover(document.body, { position: { x: 4, y: 4 } })
    render(variant.component, { hideDelay: 120 })

    const first = page.getByTestId("trigger-first").element()
    const second = page.getByTestId("trigger-second").element()
    const popup = page.getByTestId("popup").element() as HTMLElement

    expect(popup.getAttribute("popover")).toBe("hint")
    expect(popup.getAttribute("role")).toBe("tooltip")
    expect(first.getAttribute("aria-describedby")).toBe(popup.id)

    await userEvent.hover(first)

    expect(popup.matches(":popover-open")).toBe(true)
    expect(Object.hasOwn(popup.dataset, "open")).toBe(true)
    const firstLeft = popup.getBoundingClientRect().left

    await userEvent.hover(second)

    expect(popup.matches(":popover-open")).toBe(true)
    const secondLeft = popup.getBoundingClientRect().left
    expect(secondLeft).toBeGreaterThan(firstLeft)
    expect(popup.getBoundingClientRect().top - second.getBoundingClientRect().bottom).toBeCloseTo(
      6,
      0,
    )

    await userEvent.hover(document.body, { position: { x: 4, y: 4 } })
    await expect.element(page.getByTestId("popup")).not.toBeVisible()
  })

  it("Should close on Escape", async () => {
    render(variant.component, { hideDelay: 120 })

    const first = page.getByTestId("trigger-first").element()
    const popup = page.getByTestId("popup").element() as HTMLElement

    await userEvent.hover(first)
    expect(popup.matches(":popover-open")).toBe(true)

    await userEvent.keyboard("{Escape}")
    expect(popup.matches(":popover-open")).toBe(false)
    expect(Object.hasOwn(popup.dataset, "open")).toBe(false)
  })

  it("Should support class, style, --style-props, and @attach on every part", () => {
    const attachments: AttachmentLog = {}
    const mounted = render(variant.component, { attachments })

    expectSvelteApi(page.getByTestId("trigger-first").element(), "trigger-first", attachments)
    expectSvelteApi(page.getByTestId("trigger-second").element(), "trigger-second", attachments)
    expectSvelteApi(page.getByTestId("popup").element(), "popup", attachments)

    mounted.unmount()
    expectAttachmentsCleared(["trigger-first", "trigger-second", "popup"], attachments)
  })
})

it("Should render custom element tags and omit button type in polymorphic mode", () => {
  render(TooltipPolymorphic)

  const trigger = page.getByTestId("trigger-first").element()
  const popup = page.getByTestId("popup").element()

  expect(trigger.tagName).toBe("A")
  expect(trigger.hasAttribute("type")).toBe(false)
  expect(popup.tagName).toBe("ASIDE")
})

it("Should keep the shared menu trigger free of hints while open and on focus return", async () => {
  render(TooltipMenu)
  const trigger = page.getByTestId("trigger")
  const menu = page.getByTestId("menu")
  const hint = page.getByTestId("hint")

  expect(trigger.element().getAttribute("popovertarget")).toBe(menu.element().id)
  expect(trigger.element().getAttribute("aria-describedby")).toBe(hint.element().id)
  expect(menu.element().getAttribute("aria-labelledby")).toBe("actions")
  await userEvent.tab()
  await expect.element(hint).toBeVisible()
  await userEvent.keyboard("{Enter}")
  await expect.element(menu).toBeVisible()
  await expect.element(page.getByTestId("item")).toHaveFocus()
  await expect.element(hint).not.toBeVisible()
  await userEvent.hover(trigger)
  await expect.element(hint).not.toBeVisible()

  await userEvent.keyboard("{Escape}")
  await expect.element(menu).not.toBeVisible()
  await expect.element(trigger).toHaveFocus()
  await expect.element(hint).not.toBeVisible()
})

it("Should update default popup text when moving between triggers", async () => {
  render(TooltipDefault, { hideDelay: 120 })

  const first = page.getByTestId("trigger-first").element()
  const second = page.getByTestId("trigger-second").element()
  const popup = page.getByTestId("popup").element()

  await userEvent.hover(first)
  expect(popup.textContent?.trim()).toBe("First action")

  await userEvent.hover(second)
  expect(popup.textContent?.trim()).toBe("Second action")
})

it("Should hide immediately when the active trigger unmounts", async () => {
  render(TooltipUnmount)

  const trigger = page.getByTestId("trigger").element()
  const popup = page.getByTestId("popup").element() as HTMLElement

  await userEvent.hover(trigger)
  expect(popup.matches(":popover-open")).toBe(true)

  await userEvent.click(trigger)
  expect(trigger.isConnected).toBe(false)
  expect(popup.matches(":popover-open")).toBe(false)
})

it("Should keep the shared dialog trigger free of hints on focus return and unmount", async () => {
  render(TooltipDialog)

  const trigger = page.getByTestId("trigger")
  const dialog = page.getByTestId("dialog")
  const hint = page.getByTestId("hint").element() as HTMLElement

  await userEvent.tab()
  expect(hint.matches(":popover-open")).toBe(true)

  await userEvent.keyboard("{Enter}")
  await expect.element(dialog).toBeVisible()
  expect(hint.matches(":popover-open")).toBe(false)

  await userEvent.click(page.getByTestId("cancel"))
  await expect.element(dialog).not.toBeVisible()
  await expect.element(trigger).toHaveFocus()
  expect(hint.matches(":popover-open")).toBe(false)

  await userEvent.keyboard("{Enter}")
  await expect.element(dialog).toBeVisible()
  await userEvent.click(page.getByTestId("confirm"))
  expect(document.querySelector('[data-testid="dialog"]')).toBeNull()
  expect(hint.matches(":popover-open")).toBe(false)
})

import { expect, it } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../tests/contract"
import TooltipDefault from "../../../tests/fixtures/tooltip/default.svelte"
import TooltipPolymorphic from "../../../tests/fixtures/tooltip/polymorphic.svelte"
import { render } from "../../../tests/render"

describeContract({ default: TooltipDefault, polymorphic: TooltipPolymorphic }, (variant) => {
  it("Should open immediately at first trigger without gliding and glide to second trigger", async () => {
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
    expect(Object.hasOwn(popup.dataset, "gliding")).toBe(false)
    const firstX = Number.parseFloat(popup.style.getPropertyValue("--tooltip-x"))

    await userEvent.hover(second)

    expect(popup.matches(":popover-open")).toBe(true)
    expect(Object.hasOwn(popup.dataset, "gliding")).toBe(true)
    const secondX = Number.parseFloat(popup.style.getPropertyValue("--tooltip-x"))
    expect(secondX).toBeGreaterThan(firstX)
  })

  it("Should close on Escape and reset gliding state", async () => {
    render(variant.component, { hideDelay: 120 })

    const first = page.getByTestId("trigger-first").element()
    const second = page.getByTestId("trigger-second").element()
    const popup = page.getByTestId("popup").element() as HTMLElement

    await userEvent.hover(first)
    await userEvent.hover(second)
    expect(Object.hasOwn(popup.dataset, "gliding")).toBe(true)

    await userEvent.keyboard("{Escape}")
    expect(popup.matches(":popover-open")).toBe(false)
    expect(Object.hasOwn(popup.dataset, "open")).toBe(false)
    expect(Object.hasOwn(popup.dataset, "gliding")).toBe(false)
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

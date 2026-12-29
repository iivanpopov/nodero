import { on } from "svelte/events"
import { expect, it, vi } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../tests/contract"
import PopoverApi from "../../../tests/fixtures/popover/api.svelte"
import PopoverBare from "../../../tests/fixtures/popover/bare.svelte"
import PopoverDefault from "../../../tests/fixtures/popover/default.svelte"
import PopoverPair from "../../../tests/fixtures/popover/pair.svelte"
import PopoverPolymorphic from "../../../tests/fixtures/popover/polymorphic.svelte"
import { render } from "../../../tests/render"
import { Popover } from "../../index"

const getRect = async (testId: string) => {
  const el = page.getByTestId(testId).element()
  await Promise.all(el.getAnimations().map((animation) => animation.finished))
  return el.getBoundingClientRect()
}

describeContract({ default: PopoverDefault, polymorphic: PopoverPolymorphic }, ({ component }) => {
  it("Should toggle open state and close with the close button", async () => {
    render(component)
    const trigger = page.getByTestId("trigger")
    const popup = page.getByTestId("popup")

    await expect.element(popup).not.toBeVisible()

    await trigger.click()
    await expect.element(popup).toBeVisible()
    expect(popup.element().matches(":popover-open")).toBe(true)

    await trigger.click()
    await expect.element(popup).not.toBeVisible()

    await trigger.click()
    await expect.element(popup).toBeVisible()

    await page.getByTestId("close").click()
    await expect.element(popup).not.toBeVisible()
  })

  it("Should isolate trigger and popup events from the parent", async () => {
    render(component)
    const trigger = page.getByTestId("trigger")
    const popup = page.getByTestId("popup")
    const onEvent = vi.fn()
    const parent = page.getByTestId("parent").element()
    // WHY: Svelte delegates these events to the root, so the parent must use the same dispatch order.
    for (const type of ["pointerdown", "mousedown", "click"]) {
      on(parent, type, onEvent)
    }

    await trigger.click()
    await expect.element(popup).toBeVisible()
    await page.getByTestId("close").click()
    await expect.element(popup).not.toBeVisible()
    expect(onEvent).not.toHaveBeenCalled()
  })

  it("Should stay open on repeated clicks when action is show", async () => {
    render(component, { action: "show" })
    const trigger = page.getByTestId("trigger")
    const popup = page.getByTestId("popup")

    await trigger.click()
    await expect.element(popup).toBeVisible()

    await trigger.click()
    await expect.element(popup).toBeVisible()
  })

  it("Should dismiss on Escape and outside click, but stay open on inside click", async () => {
    render(component)
    const trigger = page.getByTestId("trigger")
    const popup = page.getByTestId("popup")

    await trigger.click()
    await expect.element(popup).toBeVisible()

    await popup.click()
    await expect.element(popup).toBeVisible()

    await userEvent.keyboard("{Escape}")
    await expect.element(popup).not.toBeVisible()

    await trigger.click()
    await expect.element(popup).toBeVisible()

    await userEvent.click(document.body, { position: { x: 4, y: 4 } })
    await expect.element(popup).not.toBeVisible()
  })

  it("Should position below the trigger aligned to the start with custom offset", async () => {
    render(component, {
      side: "bottom",
      align: "start",
      popupStyle: "--vessel-popover-offset: 12px",
    })
    await page.getByTestId("trigger").click()
    await expect.element(page.getByTestId("popup")).toBeVisible()

    const triggerRect = await getRect("trigger")
    const popupRect = await getRect("popup")

    expect(popupRect.top - triggerRect.bottom).toBeCloseTo(12, 0)
    expect(popupRect.left).toBeCloseTo(triggerRect.left, 0)
  })

  it("Should position centered above the trigger with default offset", async () => {
    render(component, { side: "top", align: "center" })
    await page.getByTestId("trigger").click()
    await expect.element(page.getByTestId("popup")).toBeVisible()

    const triggerRect = await getRect("trigger")
    const popupRect = await getRect("popup")
    const triggerCenterX = triggerRect.left + triggerRect.width / 2
    const popupCenterX = popupRect.left + popupRect.width / 2

    expect(triggerRect.top - popupRect.bottom).toBeCloseTo(6, 0)
    expect(popupCenterX).toBeCloseTo(triggerCenterX, 0)
  })

  it("Should position centered vertically to the right of the trigger", async () => {
    render(component, { side: "right", align: "center" })
    await page.getByTestId("trigger").click()
    await expect.element(page.getByTestId("popup")).toBeVisible()

    const triggerRect = await getRect("trigger")
    const popupRect = await getRect("popup")
    const triggerCenterY = triggerRect.top + triggerRect.height / 2
    const popupCenterY = popupRect.top + popupRect.height / 2

    expect(popupRect.left - triggerRect.right).toBeCloseTo(6, 0)
    expect(popupCenterY).toBeCloseTo(triggerCenterY, 0)
  })

  it("Should align the start edge on the right in RTL", async () => {
    const previousDir = document.documentElement.dir
    document.documentElement.dir = "rtl"
    try {
      render(component, { side: "bottom", align: "start" })
      await page.getByTestId("trigger").click()
      await expect.element(page.getByTestId("popup")).toBeVisible()

      const triggerRect = await getRect("trigger")
      const popupRect = await getRect("popup")

      expect(popupRect.right).toBeCloseTo(triggerRect.right, 0)
    } finally {
      document.documentElement.dir = previousDir
    }
  })

  it("Should flip above the trigger near the bottom viewport edge", async () => {
    render(component, {
      side: "bottom",
      align: "center",
      triggerStyle: "position: fixed; bottom: 8px; left: 50%; translate: -50% 0;",
    })
    await page.getByTestId("trigger").click()
    await expect.element(page.getByTestId("popup")).toBeVisible()

    const triggerRect = await getRect("trigger")
    const popupRect = await getRect("popup")

    expect(popupRect.bottom).toBeLessThanOrEqual(triggerRect.top)
  })

  it("Should link title and description when rendered", () => {
    render(component)
    const popupEl = page.getByTestId("popup").element()
    const titleEl = page.getByTestId("title").element()
    const descriptionEl = page.getByTestId("description").element()

    expect(popupEl.getAttribute("aria-labelledby")).toBe(titleEl.id)
    expect(popupEl.getAttribute("aria-describedby")).toBe(descriptionEl.id)
  })

  it("Should support class, style, --style-props, and @attach on every part", async () => {
    const attachments: AttachmentLog = {}
    const mounted = render(component, {
      popupStyle: "--vessel-popover-offset: 10px",
      attachments,
    })

    await page.getByTestId("trigger").click()
    await expect.element(page.getByTestId("popup")).toBeVisible()

    const parts = ["trigger", "popup", "title", "description", "close"] as const
    parts.forEach((part) => {
      expectSvelteApi(page.getByTestId(part).element(), part, attachments)
    })
    expect(
      (page.getByTestId("popup").element() as HTMLElement).style.getPropertyValue(
        "--vessel-popover-offset",
      ),
    ).toBe("10px")

    mounted.unmount()
    expectAttachmentsCleared(parts, attachments)
  })
})

it("Should control a popup without a declarative trigger and notify once per change", async () => {
  const onOpenChange = vi.fn()
  render(PopoverApi, { onOpenChange })
  const popup = page.getByTestId("popup")
  const state = page.getByTestId("state")

  await page.getByTestId("show").click()
  await page.getByTestId("show").click()
  await expect.element(popup).toBeVisible()
  await expect.element(state).toHaveTextContent("true")
  await page.getByTestId("toggle").click()
  await expect.element(popup).not.toBeVisible()
  await expect.element(state).toHaveTextContent("false")
  await page.getByTestId("toggle").click()
  await expect.element(popup).toBeVisible()
  await page.getByTestId("hide").click()
  await expect.element(popup).not.toBeVisible()
  expect(onOpenChange.mock.calls).toEqual([[true], [false], [true], [false]])

  await page.getByTestId("bind").click()
  await expect.element(popup).toBeVisible()
  await page.getByTestId("bind").click()
  await expect.element(popup).not.toBeVisible()
})

it("Should close the first auto popover when another auto popover opens", async () => {
  render(PopoverPair, { firstMode: "auto", secondMode: "auto" })
  const firstPopup = page.getByTestId("first-popup")
  const secondPopup = page.getByTestId("second-popup")

  await page.getByTestId("first-trigger").click()
  await expect.element(firstPopup).toBeVisible()

  await page.getByTestId("second-trigger").click()
  await expect.element(secondPopup).toBeVisible()
  await expect.element(firstPopup).not.toBeVisible()
})

it("Should keep manual popovers open together until explicitly closed", async () => {
  render(PopoverPair, { firstMode: "manual", secondMode: "manual" })
  const firstPopup = page.getByTestId("first-popup")
  const secondPopup = page.getByTestId("second-popup")

  await page.getByTestId("first-trigger").click()
  await page.getByTestId("second-trigger").click()
  await expect.element(firstPopup).toBeVisible()
  await expect.element(secondPopup).toBeVisible()

  await userEvent.click(document.body, { position: { x: 4, y: 4 } })
  await userEvent.keyboard("{Escape}")
  await expect.element(firstPopup).toBeVisible()
  await expect.element(secondPopup).toBeVisible()

  await page.getByTestId("first-close").click()
  await expect.element(firstPopup).not.toBeVisible()
  await expect.element(secondPopup).toBeVisible()
})

it("Should keep an auto popover open when a hint popover opens", async () => {
  render(PopoverPair, { firstMode: "auto", secondMode: "hint" })
  const firstPopup = page.getByTestId("first-popup")
  const secondPopup = page.getByTestId("second-popup")

  await page.getByTestId("first-trigger").click()
  await expect.element(firstPopup).toBeVisible()

  // WHY: Hint popovers (e.g. tooltips) open without a click outside the auto popover, which would light-dismiss it.
  ;(secondPopup.element() as HTMLElement).showPopover()
  await expect.element(firstPopup).toBeVisible()
  await expect.element(secondPopup).toBeVisible()
  expect(firstPopup.element().matches(":popover-open")).toBe(true)
  expect(secondPopup.element().matches(":popover-open")).toBe(true)
})

it("Should omit aria labels when title and description are absent", () => {
  render(PopoverBare)
  const popupWithout = page.getByTestId("popup").element()
  expect(popupWithout.getAttribute("aria-labelledby")).toBeNull()
  expect(popupWithout.getAttribute("aria-describedby")).toBeNull()
})

it("Should render custom elements through render", () => {
  render(PopoverPolymorphic)
  const triggerEl = page.getByTestId("trigger").element()
  const popupEl = page.getByTestId("popup").element()

  expect(triggerEl.getAttribute("popovertarget")).toBe(popupEl.id)
  expect(popupEl.tagName).toBe("SECTION")
  expect(popupEl.classList.contains("vsl-popover-popup")).toBe(true)
  expect(page.getByTestId("title").element().tagName).toBe("H3")
  expect(page.getByTestId("description").element().tagName).toBe("DIV")
})

it("Should require Popover context", () => {
  expect(() => render(Popover.Trigger)).toThrow()
  expect(() => render(Popover.Popup)).toThrow()
})

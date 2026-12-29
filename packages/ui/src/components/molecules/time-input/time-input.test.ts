import { expect, it, vi } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../../tests/contract"
import TimeInputDefault from "../../../../tests/fixtures/time-input/default.svelte"
import TimeInputPolymorphic from "../../../../tests/fixtures/time-input/polymorphic.svelte"
import { render } from "../../../../tests/render"

const PARTS = [
  "group",
  "input",
  "trigger",
  "popup",
  "hour-list",
  "hour-option",
  "minute-list",
  "minute-option",
] as const

describeContract({ default: TimeInputDefault, polymorphic: TimeInputPolymorphic }, (variant) => {
  it("Should apply design-system classes and pick hour and minute from the popover", async () => {
    const onValueChange = vi.fn()
    render(variant.component, { value: "08:00", onValueChange })

    const group = page.getByTestId("group").element()
    const input = page.getByTestId("input").element() as HTMLInputElement
    const trigger = page.getByTestId("trigger").element()
    const popup = page.getByTestId("popup").element()
    const hourList = page.getByTestId("hour-list").element()
    const hourOption = page.getByTestId("hour-option").element()

    expect(group.classList.contains("nds-input-group")).toBe(true)
    expect(group.classList.contains("nds-time-input-group")).toBe(true)
    expect(input.classList.contains("nds-time-input-control")).toBe(true)
    expect(trigger.classList.contains("nds-time-input-trigger")).toBe(true)
    expect(popup.classList.contains("nds-popover-popup")).toBe(true)
    expect(popup.classList.contains("nds-time-input-popup")).toBe(true)
    expect(hourList.classList.contains("nds-time-input-list")).toBe(true)
    expect(hourOption.classList.contains("nds-time-input-option")).toBe(true)

    await page.getByRole("button", { name: "Choose time" }).click()

    const hours = page.getByRole("listbox", { name: "Hour" })
    const minutes = page.getByRole("listbox", { name: "Minute" })
    await hours.getByRole("option", { name: "14" }).click()
    await minutes.getByRole("option", { name: "45" }).click()

    expect(input.value).toBe("14:45")
    expect(onValueChange).toHaveBeenLastCalledWith("14:45")
  })

  it("Should step hours and minutes with arrow keys and normalize on blur", async () => {
    render(variant.component, { value: "09:59" })

    const locator = page.getByTestId("input")
    const input = locator.element() as HTMLInputElement
    input.focus()
    input.setSelectionRange(1, 1)
    await userEvent.keyboard("{ArrowUp}")
    expect(input.value).toBe("10:59")

    await locator.fill("930")
    input.blur()
    await expect.poll(() => input.value).toBe("09:30")
  })

  it("Should disable input and trigger when disabled", () => {
    render(variant.component, { disabled: true })

    const input = page.getByTestId("input").element() as HTMLInputElement
    const trigger = page.getByTestId("trigger").element() as HTMLButtonElement

    expect(input.disabled).toBe(true)
    expect(trigger.disabled).toBe(true)
  })

  it("Should support class, style, --style-props, and @attach on every part", () => {
    const attachments: AttachmentLog = {}
    const mounted = render(variant.component, { attachments })

    for (const part of PARTS) {
      expectSvelteApi(page.getByTestId(part).element(), part, attachments)
    }

    mounted.unmount()
    expectAttachmentsCleared(PARTS, attachments)
  })
})

it("Should render custom element tags in polymorphic mode", () => {
  render(TimeInputPolymorphic)

  expect(page.getByTestId("popup").element().tagName).toBe("SECTION")
  expect(page.getByTestId("hour-list").element().tagName).toBe("SECTION")
  expect(page.getByTestId("hour-option").element().tagName).toBe("DIV")
  expect(page.getByTestId("hour-option").element().hasAttribute("type")).toBe(false)
})

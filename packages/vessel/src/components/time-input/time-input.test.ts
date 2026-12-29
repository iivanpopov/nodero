import { expect, it, vi } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../tests/contract"
import TimeInputDefault from "../../../tests/fixtures/time-input/default.svelte"
import TimeInputPolymorphic from "../../../tests/fixtures/time-input/polymorphic.svelte"
import { render } from "../../../tests/render"
import { normalizeTime, parseTimeParts, stepTime } from "./time"

describeContract({ default: TimeInputDefault, polymorphic: TimeInputPolymorphic }, (variant) => {
  it("Should normalize typed times on blur and flag invalid input", async () => {
    const onValueChange = vi.fn()
    render(variant.component, { onValueChange })

    const locator = page.getByTestId("input")
    const input = locator.element() as HTMLInputElement

    await locator.click()
    await userEvent.keyboard("930")
    input.blur()
    await expect.poll(() => input.value).toBe("09:30")
    expect(input.checkValidity()).toBe(true)
    expect(onValueChange).toHaveBeenLastCalledWith("09:30")

    await locator.fill("25:99")
    input.blur()
    expect(input.checkValidity()).toBe(false)

    await locator.fill("12:15")
    expect(input.checkValidity()).toBe(true)
  })

  it("Should step hours and minutes with arrow keys", async () => {
    render(variant.component, { value: "09:59" })

    const input = page.getByTestId("input").element() as HTMLInputElement
    input.focus()
    input.setSelectionRange(1, 1)
    await userEvent.keyboard("{ArrowUp}")
    expect(input.value).toBe("10:59")

    input.setSelectionRange(4, 4)
    await userEvent.keyboard("{ArrowUp}")
    expect(input.value).toBe("10:00")
  })

  it("Should open popup, pick hour and minute options, and mark them selected", async () => {
    const onValueChange = vi.fn()
    render(variant.component, { value: "08:00", onValueChange })

    const input = page.getByTestId("input").element() as HTMLInputElement
    const trigger = page.getByTestId("trigger")
    await trigger.click()
    expect(trigger.element().getAttribute("aria-expanded")).toBe("true")

    const hourOption = page.getByTestId("hour-option")
    const minuteOption = page.getByTestId("minute-option")

    await hourOption.click()
    expect(input.value).toBe("14:00")
    expect(hourOption.element().getAttribute("aria-selected")).toBe("true")

    await minuteOption.click()
    expect(input.value).toBe("14:45")
    expect(minuteOption.element().getAttribute("aria-selected")).toBe("true")
    expect(onValueChange).toHaveBeenLastCalledWith("14:45")
  })

  it("Should disable input and trigger when disabled", () => {
    const onValueChange = vi.fn()
    render(variant.component, { value: "08:00", disabled: true, onValueChange })

    const input = page.getByTestId("input").element() as HTMLInputElement
    const trigger = page.getByTestId("trigger").element() as HTMLElement

    expect(input.disabled).toBe(true)
    expect(
      trigger instanceof HTMLButtonElement
        ? trigger.disabled
        : trigger.getAttribute("aria-disabled") === "true",
    ).toBe(true)

    page
      .getByTestId("hour-option")
      .element()
      .dispatchEvent(new MouseEvent("click", { bubbles: true }))
    expect(input.value).toBe("08:00")
    expect(onValueChange).not.toHaveBeenCalled()
  })

  it("Should support class, style, --style-props, and @attach on every part", () => {
    const attachments: AttachmentLog = {}
    const mounted = render(variant.component, { attachments })

    const parts = [
      "input",
      "trigger",
      "popup",
      "hour-list",
      "hour-option",
      "minute-list",
      "minute-option",
    ]
    for (const part of parts) {
      expectSvelteApi(page.getByTestId(part).element(), part, attachments)
    }

    mounted.unmount()
    expectAttachmentsCleared(parts, attachments)
  })
})

it("Should render custom element tags and omit native button defaults in polymorphic mode", () => {
  render(TimeInputPolymorphic)

  expect(page.getByTestId("popup").element().tagName).toBe("SECTION")
  expect(page.getByTestId("hour-list").element().tagName).toBe("SECTION")
  expect(page.getByTestId("hour-option").element().tagName).toBe("DIV")
  expect(page.getByTestId("hour-option").element().hasAttribute("type")).toBe(false)
})

it("Should normalize, parse, and step time values cleanly", () => {
  expect(normalizeTime("")).toBe("")
  expect(normalizeTime("9:5")).toBe("09:05")
  expect(normalizeTime("9")).toBe("09:00")
  expect(normalizeTime("930")).toBe("09:30")
  expect(normalizeTime("2359")).toBe("23:59")
  expect(normalizeTime("24:00")).toBeNull()
  expect(normalizeTime("12:60")).toBeNull()
  expect(normalizeTime("abc")).toBeNull()

  expect(parseTimeParts("09:30")).toEqual({ hour: "09", minute: "30" })
  expect(parseTimeParts("bad")).toEqual({ hour: "", minute: "" })

  expect(stepTime({ hour: "23", minute: "59" }, true, 1)).toBe("00:59")
  expect(stepTime({ hour: "00", minute: "00" }, true, -1)).toBe("23:00")
  expect(stepTime({ hour: "10", minute: "59" }, false, 1)).toBe("10:00")
  expect(stepTime({ hour: "10", minute: "00" }, false, -1)).toBe("10:59")
})

import { expect, it } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../../tests/contract"
import TooltipDefault from "../../../../tests/fixtures/tooltip/default.svelte"
import TooltipPolymorphic from "../../../../tests/fixtures/tooltip/polymorphic.svelte"
import { render } from "../../../../tests/render"

describeContract({ default: TooltipDefault, polymorphic: TooltipPolymorphic }, (variant) => {
  it("Should merge nds-tooltip class and toggle translate transition only when gliding", async () => {
    await userEvent.hover(document.body, { position: { x: 4, y: 4 } })
    render(variant.component, { hideDelay: 120 })

    const first = page.getByTestId("trigger-first").element()
    const second = page.getByTestId("trigger-second").element()
    const popup = page.getByTestId("popup").element() as HTMLElement

    expect(popup.classList.contains("nds-tooltip")).toBe(true)

    await userEvent.hover(first)
    expect(Object.hasOwn(popup.dataset, "gliding")).toBe(false)
    expect(getComputedStyle(popup).transitionProperty).not.toContain("translate")

    await userEvent.hover(second)
    expect(Object.hasOwn(popup.dataset, "gliding")).toBe(true)
    expect(getComputedStyle(popup).transitionProperty).toContain("translate")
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

it("Should render custom element tag in polymorphic mode", () => {
  render(TooltipPolymorphic)

  expect(page.getByTestId("popup").element().tagName).toBe("ASIDE")
})

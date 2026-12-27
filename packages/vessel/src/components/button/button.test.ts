import { expect, it, vi } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../tests/contract"
import ButtonDefault from "../../../tests/fixtures/button/default.svelte"
import ButtonPolymorphic from "../../../tests/fixtures/button/polymorphic.svelte"
import { render } from "../../../tests/render"

const BUTTON_TEST_ID = "button"

describeContract({ default: ButtonDefault, polymorphic: ButtonPolymorphic }, ({ component }) => {
  it("Should invoke click handler when enabled", async () => {
    const onClick = vi.fn()
    render(component, { onClick })

    await page.getByTestId(BUTTON_TEST_ID).click()
    expect(onClick).toHaveBeenCalledTimes(1)
  })

  it("Should block click and keyboard activation when aria-disabled", async () => {
    const onClick = vi.fn()
    render(component, { ariaDisabled: true, onClick })

    const control = page.getByTestId(BUTTON_TEST_ID).element() as HTMLElement
    control.click()
    control.focus()
    await userEvent.keyboard("{Enter}")
    await userEvent.keyboard(" ")
    expect(onClick).not.toHaveBeenCalled()
  })

  it("Should support class, style, --style-props, and @attach", () => {
    const attachments: AttachmentLog = {}
    const mounted = render(component, { attachments })

    expectSvelteApi(page.getByTestId(BUTTON_TEST_ID).element(), "button", attachments)

    mounted.unmount()
    expectAttachmentsCleared(["button"], attachments)
  })
})

it("Should emit type=button by default and omit it on polymorphic render", () => {
  const base = render(ButtonDefault)
  expect((page.getByTestId(BUTTON_TEST_ID).element() as HTMLButtonElement).type).toBe("button")
  base.unmount()

  render(ButtonPolymorphic)
  const link = page.getByTestId(BUTTON_TEST_ID).element() as HTMLAnchorElement
  expect(link.tagName).toBe("A")
  expect(link.getAttribute("type")).toBeNull()
})

import { expect, it } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../../tests/contract"
import EmptyDefault from "../../../../tests/fixtures/empty/default.svelte"
import EmptyPolymorphic from "../../../../tests/fixtures/empty/polymorphic.svelte"
import { render } from "../../../../tests/render"

const EMPTY_PARTS = ["empty", "icon", "title", "description", "actions"] as const

describeContract({ default: EmptyDefault, polymorphic: EmptyPolymorphic }, ({ component }) => {
  it("Should render empty state heading, description, action, and dashed border", async () => {
    render(component)

    await expect.element(page.getByRole("heading", { name: "No device groups" })).toBeVisible()
    await expect
      .element(page.getByText("Create a group to organize devices and API keys."))
      .toBeVisible()
    await expect.element(page.getByRole("button", { name: "Create device group" })).toBeVisible()

    const root = page.getByTestId("empty").element()
    expect(root.classList.contains("nds-empty")).toBe(true)
    expect(page.getByTestId("icon").element().classList.contains("nds-empty-icon")).toBe(true)
    expect(page.getByTestId("title").element().classList.contains("nds-empty-title")).toBe(true)
    expect(
      page.getByTestId("description").element().classList.contains("nds-empty-description"),
    ).toBe(true)
    expect(page.getByTestId("actions").element().classList.contains("nds-empty-actions")).toBe(true)
    expect(getComputedStyle(root).borderTopStyle).toBe("dashed")
  })

  it("Should support class, style, --style-props, and @attach on every part", () => {
    const attachments: AttachmentLog = {}
    const mounted = render(component, { attachments })

    EMPTY_PARTS.forEach((part) => {
      expectSvelteApi(page.getByTestId(part).element(), part, attachments)
    })

    mounted.unmount()
    expectAttachmentsCleared(EMPTY_PARTS, attachments)
  })
})

it("Should render custom elements through render", () => {
  render(EmptyPolymorphic)

  expect(page.getByTestId("empty").element().tagName).toBe("SECTION")
  expect(page.getByTestId("title").element().tagName).toBe("H3")
  expect(page.getByTestId("description").element().tagName).toBe("DIV")
})

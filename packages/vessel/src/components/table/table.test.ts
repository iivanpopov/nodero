import { expect, it } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../tests/contract"
import TableDefault from "../../../tests/fixtures/table/default.svelte"
import TablePolymorphic from "../../../tests/fixtures/table/polymorphic.svelte"
import { render } from "../../../tests/render"

const TABLE_PARTS = [
  "root",
  "content",
  "caption",
  "header",
  "row",
  "head",
  "body",
  "cell",
  "footer",
] as const

describeContract({ default: TableDefault, polymorphic: TablePolymorphic }, ({ component }) => {
  it("Should expose scrollable region and tabindex when labelled", async () => {
    render(component, { label: "API keys" })

    const region = page.getByRole("region", { name: "API keys" })
    await expect.element(region).toBeVisible()
    expect(region.element().getAttribute("tabindex")).toBe("0")
    expect((page.getByTestId("head").element() as HTMLElement).dataset.align).toBe("end")
    expect((page.getByTestId("cell").element() as HTMLElement).dataset.align).toBe("center")
  })

  it("Should omit region role and tabindex when unlabelled", () => {
    render(component)

    const root = page.getByTestId("root").element()
    expect(root.getAttribute("role")).toBeNull()
    expect(root.getAttribute("tabindex")).toBeNull()
    expect(root.classList.contains("vsl-table-root")).toBe(true)
  })

  it("Should support class, style, --style-props, and @attach on every part", () => {
    const attachments: AttachmentLog = {}
    const mounted = render(component, { label: "API keys", attachments })

    TABLE_PARTS.forEach((part) => {
      expectSvelteApi(page.getByTestId(part).element(), part, attachments)
    })

    mounted.unmount()
    expectAttachmentsCleared(TABLE_PARTS, attachments)
  })
})

it("Should render custom root element through render", () => {
  render(TablePolymorphic)

  const root = page.getByTestId("root").element()
  expect(root.tagName).toBe("SECTION")
  expect(root.classList.contains("vsl-table-root")).toBe(true)
})

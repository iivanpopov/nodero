import { expect, it } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../../tests/contract"
import TableDefault from "../../../../tests/fixtures/table/default.svelte"
import TablePolymorphic from "../../../../tests/fixtures/table/polymorphic.svelte"
import { render } from "../../../../tests/render"

const TABLE_PARTS = [
  ["root", "nds-table-root"],
  ["content", "nds-table"],
  ["caption", "nds-table-caption"],
  ["header", "nds-table-header"],
  ["row", "nds-table-row"],
  ["head", "nds-table-head"],
  ["body", "nds-table-body"],
  ["cell", "nds-table-cell"],
  ["footer", "nds-table-footer"],
] as const

describeContract({ default: TableDefault, polymorphic: TablePolymorphic }, ({ component }) => {
  it("Should apply design-system classes on every table part", () => {
    render(component)

    TABLE_PARTS.forEach(([testId, className]) => {
      expect(page.getByTestId(testId).element().classList.contains(className), className).toBe(true)
    })
  })

  it("Should support class, style, --style-props, and @attach on every part", () => {
    const attachments: AttachmentLog = {}
    const mounted = render(component, { attachments })

    TABLE_PARTS.forEach(([testId]) => {
      expectSvelteApi(page.getByTestId(testId).element(), testId, attachments)
    })

    mounted.unmount()
    expectAttachmentsCleared(
      TABLE_PARTS.map(([testId]) => testId),
      attachments,
    )
  })
})

it("Should render custom root element through render", () => {
  render(TablePolymorphic)

  expect(page.getByTestId("root").element().tagName).toBe("SECTION")
})

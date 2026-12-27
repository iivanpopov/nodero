import { expect, it } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../../tests/contract"
import FieldDefault from "../../../../tests/fixtures/field/default.svelte"
import FieldPolymorphic from "../../../../tests/fixtures/field/polymorphic.svelte"
import { render } from "../../../../tests/render"

const FIELD_PARTS = ["root", "label", "control", "description", "error"] as const

describeContract({ default: FieldDefault, polymorphic: FieldPolymorphic }, ({ component }) => {
  it("Should apply design-system classes on every field part", () => {
    render(component, { errors: ["Required"] })

    expect(page.getByTestId("root").element().classList.contains("nds-field")).toBe(true)
    expect(page.getByTestId("label").element().classList.contains("nds-field-label")).toBe(true)
    expect(page.getByTestId("control").element().classList.contains("nds-input")).toBe(true)
    expect(
      page.getByTestId("description").element().classList.contains("nds-field-description"),
    ).toBe(true)
    expect(page.getByTestId("error").element().classList.contains("nds-field-error")).toBe(true)
  })

  it("Should support class, style, --style-props, and @attach on every part", () => {
    const attachments: AttachmentLog = {}
    const mounted = render(component, { errors: ["Required"], attachments })

    FIELD_PARTS.forEach((part) => {
      expectSvelteApi(page.getByTestId(part).element(), part, attachments)
    })

    mounted.unmount()
    expectAttachmentsCleared(FIELD_PARTS, attachments)
  })
})

it("Should render custom elements through render", () => {
  render(FieldPolymorphic, { errors: ["Required"] })

  expect(page.getByTestId("root").element().tagName).toBe("SECTION")
  expect(page.getByTestId("control").element().tagName).toBe("TEXTAREA")
})

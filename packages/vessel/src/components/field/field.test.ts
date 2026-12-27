import { expect, it } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../tests/contract"
import FieldDefault from "../../../tests/fixtures/field/default.svelte"
import FieldPolymorphic from "../../../tests/fixtures/field/polymorphic.svelte"
import { render } from "../../../tests/render"
import { Field } from "../../index"

const ROOT_TEST_ID = "root"
const LABEL_TEST_ID = "label"
const CONTROL_TEST_ID = "control"
const DESCRIPTION_TEST_ID = "description"
const ERROR_TEST_ID = "error"

describeContract({ default: FieldDefault, polymorphic: FieldPolymorphic }, ({ component }) => {
  it("Should wire label, description, and control relationships", () => {
    render(component)
    const label = page.getByTestId(LABEL_TEST_ID).element() as HTMLLabelElement
    const control = page.getByTestId(CONTROL_TEST_ID).element()
    const description = page.getByTestId(DESCRIPTION_TEST_ID).element()
    const error = page.getByTestId(ERROR_TEST_ID).element()

    expect(label.htmlFor).toBe(control.id)
    expect(control.getAttribute("aria-describedby")).toBe(description.id)
    expect(control.getAttribute("aria-invalid")).toBeNull()
    expect(error.getAttribute("role")).toBe("status")
    expect(error.textContent?.trim()).toBe("")
  })

  it("Should display first non-empty error, mark field invalid, and link error in aria-describedby", async () => {
    render(component, { errors: [{ message: "" }, { message: "Enter a workspace name." }] })
    const root = page.getByTestId(ROOT_TEST_ID).element() as HTMLElement
    const control = page.getByTestId(CONTROL_TEST_ID).element()
    const description = page.getByTestId(DESCRIPTION_TEST_ID).element()
    const error = page.getByTestId(ERROR_TEST_ID)

    await expect.element(error).toBeVisible()
    expect(error.element().textContent?.trim()).toBe("Enter a workspace name.")
    expect(Object.hasOwn(root.dataset, "invalid")).toBe(true)
    expect(control.getAttribute("aria-invalid")).toBe("true")
    expect(control.getAttribute("aria-describedby")).toBe(`${description.id} ${error.element().id}`)
  })

  it("Should propagate disabled state to control and root", () => {
    render(component, { disabled: true })
    const root = page.getByTestId(ROOT_TEST_ID).element() as HTMLElement
    const control = page.getByTestId(CONTROL_TEST_ID).element() as HTMLInputElement

    expect(Object.hasOwn(root.dataset, "disabled")).toBe(true)
    expect(control.disabled).toBe(true)
  })

  it("Should focus control when clicking label and allow typing", async () => {
    render(component)
    const control = page.getByTestId(CONTROL_TEST_ID).element() as HTMLInputElement

    await page.getByTestId(LABEL_TEST_ID).click()
    expect(document.activeElement).toBe(control)

    await userEvent.keyboard("Nodero")
    expect(control.value).toBe("Nodero")
  })

  it("Should support class, style, --style-props, and @attach on every part", () => {
    const attachments: AttachmentLog = {}
    const mounted = render(component, { errors: ["Required"], attachments })
    const parts = [ROOT_TEST_ID, LABEL_TEST_ID, CONTROL_TEST_ID, DESCRIPTION_TEST_ID, ERROR_TEST_ID]

    parts.forEach((part) => {
      expectSvelteApi(page.getByTestId(part).element(), part, attachments)
    })

    mounted.unmount()
    expectAttachmentsCleared(parts, attachments)
  })
})

it("Should sync custom control id and render custom elements through render", () => {
  render(FieldPolymorphic, { errors: ["Required"] })

  const root = page.getByTestId(ROOT_TEST_ID).element()
  const label = page.getByTestId(LABEL_TEST_ID).element() as HTMLLabelElement
  const control = page.getByTestId(CONTROL_TEST_ID).element()

  expect(root.tagName).toBe("SECTION")
  expect(control.tagName).toBe("TEXTAREA")
  expect(control.id).toBe("custom-control")
  expect(label.htmlFor).toBe("custom-control")
  expect(page.getByTestId(DESCRIPTION_TEST_ID).element().tagName).toBe("DIV")
  expect(page.getByTestId(ERROR_TEST_ID).element().tagName).toBe("DIV")
})

it("Should require Field context", () => {
  expect(() => render(Field.Label)).toThrow()
  expect(() => render(Field.Control)).toThrow()
  expect(() => render(Field.Error)).toThrow()
})

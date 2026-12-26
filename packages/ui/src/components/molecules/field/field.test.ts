import { expect, it } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import FieldBasic from "../../../../tests/fixtures/field/field-basic.svelte"
import { render } from "../../../../tests/render"
import { Field } from "../../../index"

const ROOT_TEST_ID = "root"
const LABEL_TEST_ID = "label"
const CONTROL_TEST_ID = "control"
const DESCRIPTION_TEST_ID = "description"
const ERROR_TEST_ID = "error"

it("Should wire label, description, and control relationships", () => {
  render(FieldBasic)
  const label = page.getByTestId(LABEL_TEST_ID).element() as HTMLLabelElement
  const control = page.getByTestId(CONTROL_TEST_ID).element() as HTMLInputElement
  const description = page.getByTestId(DESCRIPTION_TEST_ID).element()
  const error = page.getByTestId(ERROR_TEST_ID).element()

  expect(label.htmlFor).toBe(control.id)
  expect(control.getAttribute("aria-describedby")).toBe(description.id)
  expect(control.getAttribute("aria-invalid")).toBeNull()
  expect(error.getAttribute("role")).toBe("status")
  expect(error.textContent?.trim()).toBe("")
})

it("Should display error message, mark field invalid, and link error in aria-describedby", async () => {
  render(FieldBasic, { errors: [{ message: "Enter a workspace name." }] })
  const root = page.getByTestId(ROOT_TEST_ID).element() as HTMLElement
  const control = page.getByTestId(CONTROL_TEST_ID).element() as HTMLInputElement
  const description = page.getByTestId(DESCRIPTION_TEST_ID).element()
  const error = page.getByTestId(ERROR_TEST_ID)

  await expect.element(error).toBeVisible()
  expect(error.element().textContent?.trim()).toBe("Enter a workspace name.")
  expect(Object.hasOwn(root.dataset, "invalid")).toBe(true)
  expect(control.getAttribute("aria-invalid")).toBe("true")
  expect(control.getAttribute("aria-describedby")).toBe(`${description.id} ${error.element().id}`)
})

it("Should propagate disabled state to control and root", () => {
  render(FieldBasic, { disabled: true })
  const root = page.getByTestId(ROOT_TEST_ID).element() as HTMLElement
  const control = page.getByTestId(CONTROL_TEST_ID).element() as HTMLInputElement

  expect(Object.hasOwn(root.dataset, "disabled")).toBe(true)
  expect(control.disabled).toBe(true)
})

it("Should focus control when clicking label and allow typing", async () => {
  render(FieldBasic)
  const control = page.getByTestId(CONTROL_TEST_ID).element() as HTMLInputElement

  await page.getByTestId(LABEL_TEST_ID).click()
  expect(document.activeElement).toBe(control)

  await userEvent.keyboard("Nodero")
  expect(control.value).toBe("Nodero")
})

it("Should require Field context", () => {
  expect(() => render(Field.Label)).toThrow()
  expect(() => render(Field.Control)).toThrow()
  expect(() => render(Field.Error)).toThrow()
})

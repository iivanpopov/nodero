import { expect, it } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import type { InputSize } from "./types"
import InputPolymorphic from "../../../../tests/fixtures/input/input-polymorphic.svelte"
import { render } from "../../../../tests/render"
import { Input } from "../../../index"

const SIZES: InputSize[] = ["sm", "md", "lg"]

const INPUT_TEST_ID = "input"

const resolveTokenColor = (token: string) => {
  const probe = document.createElement("span")
  probe.style.color = `var(${token})`
  document.body.append(probe)
  const color = getComputedStyle(probe).color
  probe.remove()
  return color
}

it("Should render as default", () => {
  render(Input, { "data-testid": INPUT_TEST_ID, "aria-label": "Workspace name" })
  const input = page.getByTestId(INPUT_TEST_ID).element() as HTMLInputElement

  expect(input.tagName).toBe("INPUT")
  expect(input.type).toBe("text")
  expect(input.dataset.size).toBe("md")
  expect(input.classList.contains("nds-input")).toBe(true)
})

SIZES.forEach((size) => {
  it(`Should apply "${size}" size`, () => {
    render(Input, { "data-testid": INPUT_TEST_ID, "aria-label": "Workspace name", size })
    const input = page.getByTestId(INPUT_TEST_ID).element()

    expect(input.dataset.size).toBe(size)
    expect(input.classList.contains("nds-input")).toBe(true)
  })
})

it("Should merge class, forward style and native attributes", () => {
  render(Input, {
    "data-testid": INPUT_TEST_ID,
    id: "workspace-input",
    "aria-label": "Workspace name",
    placeholder: "My Team",
    class: "custom-input",
    style: "letter-spacing: 0.02em;",
  })
  const input = page.getByTestId(INPUT_TEST_ID).element() as HTMLInputElement

  expect(input.id).toBe("workspace-input")
  expect(input.getAttribute("aria-label")).toBe("Workspace name")
  expect(input.placeholder).toBe("My Team")
  expect(input.classList.contains("nds-input")).toBe(true)
  expect(input.classList.contains("custom-input")).toBe(true)
  expect(input.style.letterSpacing).toBe("0.02em")
})

it("Should render through the render snippet and merge props", () => {
  render(InputPolymorphic)
  const input = page.getByTestId(INPUT_TEST_ID).element() as HTMLInputElement

  expect(input.tagName).toBe("INPUT")
  expect(input.classList.contains("nds-input")).toBe(true)
  expect(input.classList.contains("custom-input")).toBe(true)
  expect(input.style.letterSpacing).toBe("0.02em")
  expect(input.getAttribute("aria-label")).toBe("Workspace name")
})

it("Should update value on typing and highlight invalid state", async () => {
  const dangerColor = resolveTokenColor("--danger")
  render(Input, {
    "data-testid": INPUT_TEST_ID,
    "aria-label": "Workspace name",
    "aria-invalid": "true",
  })
  const locator = page.getByTestId(INPUT_TEST_ID)
  const input = locator.element() as HTMLInputElement

  expect(getComputedStyle(input).borderColor).toBe(dangerColor)

  await locator.click()
  await userEvent.keyboard("Nodero")
  expect(input.value).toBe("Nodero")
})

it("Should prevent interaction when disabled", () => {
  render(Input, {
    "data-testid": INPUT_TEST_ID,
    "aria-label": "Workspace name",
    disabled: true,
  })
  const input = page.getByTestId(INPUT_TEST_ID).element() as HTMLInputElement

  expect(input.disabled).toBe(true)
  expect(getComputedStyle(input).pointerEvents).toBe("none")
})

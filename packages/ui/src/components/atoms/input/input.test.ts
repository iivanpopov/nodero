import { expect, it } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import type { InputSize } from "./types"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
  resolveToken,
} from "../../../../tests/contract"
import InputDefault from "../../../../tests/fixtures/input/default.svelte"
import InputPolymorphic from "../../../../tests/fixtures/input/polymorphic.svelte"
import { render } from "../../../../tests/render"

const SIZES: InputSize[] = ["sm", "md", "lg"]
const INPUT_TEST_ID = "input"

describeContract({ default: InputDefault, polymorphic: InputPolymorphic }, ({ component }) => {
  it("Should render with md size and nds-input class by default", () => {
    render(component, { placeholder: "My Team" })
    const input = page.getByTestId(INPUT_TEST_ID).element() as HTMLInputElement

    expect(input.tagName).toBe("INPUT")
    expect(input.type).toBe("text")
    expect(input.dataset.size).toBe("md")
    expect(input.placeholder).toBe("My Team")
    expect(input.classList.contains("nds-input")).toBe(true)
  })

  SIZES.forEach((size) => {
    it(`Should apply "${size}" size`, () => {
      render(component, { size })
      const input = page.getByTestId(INPUT_TEST_ID).element()

      expect(input.dataset.size).toBe(size)
      expect(input.classList.contains("nds-input")).toBe(true)
    })
  })

  it("Should update value on typing and highlight invalid state", async () => {
    const dangerColor = resolveToken("color", "--danger")
    render(component, { invalid: true })
    const locator = page.getByTestId(INPUT_TEST_ID)
    const input = locator.element() as HTMLInputElement

    expect(getComputedStyle(input).borderColor).toBe(dangerColor)

    await locator.click()
    await userEvent.keyboard("Nodero")
    expect(input.value).toBe("Nodero")
  })

  it("Should prevent interaction when disabled", () => {
    render(component, { disabled: true })
    const input = page.getByTestId(INPUT_TEST_ID).element() as HTMLInputElement

    expect(input.disabled).toBe(true)
    expect(getComputedStyle(input).pointerEvents).toBe("none")
  })

  it("Should support class, style, --style-props, and @attach", () => {
    const attachments: AttachmentLog = {}
    const mounted = render(component, { attachments })

    expectSvelteApi(page.getByTestId(INPUT_TEST_ID).element(), "input", attachments)

    mounted.unmount()
    expectAttachmentsCleared(["input"], attachments)
  })
})

it("Should hide native spin buttons on number inputs", () => {
  render(InputDefault, {})
  const input = page.getByTestId(INPUT_TEST_ID).element() as HTMLInputElement
  input.type = "number"

  expect(getComputedStyle(input).appearance).toBe("textfield")
})

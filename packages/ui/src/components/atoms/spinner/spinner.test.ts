import { expect, it } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import { expectAttachmentsCleared, expectSvelteApi } from "../../../../tests/contract"
import SpinnerDefault from "../../../../tests/fixtures/spinner/default.svelte"
import { render } from "../../../../tests/render"

it("Should hide unlabelled spinner from assistive tech", () => {
  render(SpinnerDefault)
  const spinner = page.getByTestId("spinner").element()

  expect(spinner.classList.contains("nds-spinner")).toBe(true)
  expect(spinner.getAttribute("aria-hidden")).toBe("true")
  expect(spinner.getAttribute("role")).toBeNull()
})

it("Should expose status role when aria-label or aria-labelledby is provided", () => {
  const withLabel = render(SpinnerDefault, { ariaLabel: "Loading" })
  const labelled = page.getByTestId("spinner").element()
  expect(labelled.getAttribute("role")).toBe("status")
  expect(labelled.getAttribute("aria-hidden")).toBeNull()
  withLabel.unmount()

  render(SpinnerDefault, { ariaLabelledBy: "saving-label" })
  const labelledBy = page.getByTestId("spinner").element()
  expect(labelledBy.getAttribute("role")).toBe("status")
  expect(labelledBy.getAttribute("aria-hidden")).toBeNull()
})

it("Should support class, style, --style-props, and @attach", () => {
  const attachments: AttachmentLog = {}
  const mounted = render(SpinnerDefault, { attachments })

  expectSvelteApi(page.getByTestId("spinner").element(), "spinner", attachments)

  mounted.unmount()
  expectAttachmentsCleared(["spinner"], attachments)
})

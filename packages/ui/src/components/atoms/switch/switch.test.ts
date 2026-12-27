import { expect, it } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import { expectAttachmentsCleared, expectSvelteApi } from "../../../../tests/contract"
import SwitchDefault from "../../../../tests/fixtures/switch/default.svelte"
import { render } from "../../../../tests/render"

it("Should animate the thumb transition when toggled", async () => {
  render(SwitchDefault)

  const toggle = page.getByRole("switch", { name: "Disable animations" })
  const input = toggle.element() as HTMLInputElement

  expect(input.classList.contains("nds-switch")).toBe(true)

  let animationsOnChange = 0
  input.addEventListener("change", () => {
    animationsOnChange = input.getAnimations({ subtree: true }).length
  })

  await toggle.click()
  expect(animationsOnChange).toBeGreaterThan(0)
})

it("Should support class, style, --style-props, and @attach", () => {
  const attachments: AttachmentLog = {}
  const mounted = render(SwitchDefault, { attachments })

  expectSvelteApi(page.getByTestId("switch").element(), "switch", attachments)

  mounted.unmount()
  expectAttachmentsCleared(["switch"], attachments)
})

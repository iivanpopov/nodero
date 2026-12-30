import { expect, it } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../../tests/contract"
import ComboboxDefault from "../../../../tests/fixtures/combobox/default.svelte"
import ComboboxPolymorphic from "../../../../tests/fixtures/combobox/polymorphic.svelte"
import { render } from "../../../../tests/render"

const ALWAYS_MOUNTED_PARTS = [
  ["trigger", "trigger", "nds-combobox-trigger"],
  ["value", "value", "nds-combobox-value"],
  ["popup", "popup", "nds-combobox-popup"],
  ["input", "input", "nds-combobox-input"],
  ["list", "list", "nds-combobox-list"],
  ["empty", "empty", "nds-combobox-empty"],
  ["group", "group", "nds-combobox-group"],
  ["group-label", "group-label", "nds-combobox-group-label"],
  ["item-alpha", "item", "nds-combobox-item"],
  ["check-alpha", "item-indicator", "nds-combobox-item-indicator"],
  ["separator", "separator", "nds-combobox-separator"],
] as const

describeContract(
  { default: ComboboxDefault, polymorphic: ComboboxPolymorphic },
  ({ component }) => {
    it("Should apply design-system classes and rotate chevron when open", async () => {
      render(component)
      const trigger = page.getByTestId("trigger")
      const chevron = page.getByTestId("chevron")

      ALWAYS_MOUNTED_PARTS.forEach(([testId, , className]) => {
        expect(page.getByTestId(testId).element().classList.contains(className), className).toBe(
          true,
        )
      })

      await trigger.click()
      await expect.element(page.getByTestId("popup")).toBeVisible()
      await expect.element(trigger).toHaveAttribute("aria-expanded", "true")
      await expect
        .poll(() => getComputedStyle(chevron.element()).rotate, { timeout: 5000 })
        .toBe("-180deg")
    })

    it("Should support class, style, --style-props, and @attach on every part", async () => {
      const attachments: AttachmentLog = {}
      const mounted = render(component, { attachments })

      await page.getByTestId("trigger").click()
      await expect.element(page.getByTestId("popup")).toBeVisible()

      ALWAYS_MOUNTED_PARTS.forEach(([testId, part]) => {
        expectSvelteApi(page.getByTestId(testId).element(), part, attachments)
      })

      await page.getByTestId("input").fill("alpha")
      await expect.element(page.getByTestId("clear")).toBeVisible()
      expect(page.getByTestId("clear").element().classList.contains("nds-combobox-clear")).toBe(
        true,
      )
      expectSvelteApi(page.getByTestId("clear").element(), "clear", attachments)

      mounted.unmount()
      expectAttachmentsCleared(
        [...ALWAYS_MOUNTED_PARTS.map(([, part]) => part), "clear"],
        attachments,
      )
    })
  },
)

it("Should render custom elements through render", () => {
  render(ComboboxPolymorphic)

  expect(page.getByTestId("popup").element().tagName).toBe("SECTION")
  expect(page.getByTestId("list").element().tagName).toBe("UL")
  expect(page.getByTestId("item-alpha").element().tagName).toBe("LI")
})

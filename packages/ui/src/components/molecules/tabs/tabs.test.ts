import { expect, it } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../../tests/contract"
import TabsDefault from "../../../../tests/fixtures/tabs/default.svelte"
import TabsPolymorphic from "../../../../tests/fixtures/tabs/polymorphic.svelte"
import { render } from "../../../../tests/render"

describeContract({ default: TabsDefault, polymorphic: TabsPolymorphic }, (variant) => {
  it("Should merge nds classes and switch tabs", async () => {
    render(variant.component)

    expect(page.getByTestId("root").element().classList.contains("nds-tabs")).toBe(true)
    expect(page.getByTestId("list").element().classList.contains("nds-tabs-list")).toBe(true)
    expect(page.getByTestId("tab-rules").element().classList.contains("nds-tabs-tab")).toBe(true)
    expect(page.getByTestId("panel-rules").element().classList.contains("nds-tabs-panel")).toBe(
      true,
    )

    await page.getByTestId("tab-variables").click()
    expect(page.getByTestId("tab-variables").element().getAttribute("aria-selected")).toBe("true")
  })

  it("Should support class, style, --style-props, and @attach on every part", () => {
    const attachments: AttachmentLog = {}
    const mounted = render(variant.component, { attachments })

    const parts = ["root", "list", "tab-rules", "tab-variables", "panel-rules", "panel-variables"]
    for (const part of parts) {
      expectSvelteApi(page.getByTestId(part).element(), part, attachments)
    }

    mounted.unmount()
    expectAttachmentsCleared(parts, attachments)
  })
})

it("Should render custom element tags in polymorphic mode", () => {
  render(TabsPolymorphic)

  expect(page.getByTestId("tab-rules").element().tagName).toBe("A")
})

import { expect, it } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../tests/contract"
import TabsDefault from "../../../tests/fixtures/tabs/default.svelte"
import TabsPolymorphic from "../../../tests/fixtures/tabs/polymorphic.svelte"
import { render } from "../../../tests/render"

describeContract({ default: TabsDefault, polymorphic: TabsPolymorphic }, (variant) => {
  it("Should switch active tab and linked panel on click and arrow keys", async () => {
    render(variant.component)

    const rulesTab = page.getByTestId("tab-rules")
    const varsTab = page.getByTestId("tab-variables")
    const rulesPanel = page.getByTestId("panel-rules").element() as HTMLElement
    const varsPanel = page.getByTestId("panel-variables").element() as HTMLElement

    expect(rulesTab.element().getAttribute("aria-selected")).toBe("true")
    expect(rulesPanel.hidden).toBe(false)
    expect(varsPanel.hidden).toBe(true)

    await varsTab.click()
    expect(varsTab.element().getAttribute("aria-selected")).toBe("true")
    expect(rulesPanel.hidden).toBe(true)
    expect(varsPanel.hidden).toBe(false)

    await userEvent.keyboard("{ArrowLeft}")
    expect(rulesTab.element().getAttribute("aria-selected")).toBe("true")
    expect(rulesPanel.hidden).toBe(false)
  })

  it("Should block activation when tab is aria-disabled", async () => {
    render(variant.component, { disableSecond: true })

    const varsTab = page.getByTestId("tab-variables")
    ;(varsTab.element() as HTMLElement).click()

    expect(page.getByTestId("tab-rules").element().getAttribute("aria-selected")).toBe("true")
    expect((page.getByTestId("panel-rules").element() as HTMLElement).hidden).toBe(false)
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

it("Should render custom element tags without type=button in polymorphic mode", () => {
  render(TabsPolymorphic)

  expect(page.getByTestId("root").element().tagName).toBe("SECTION")
  expect(page.getByTestId("tab-rules").element().tagName).toBe("A")
  expect(page.getByTestId("tab-rules").element().hasAttribute("type")).toBe(false)
  expect(page.getByTestId("panel-rules").element().tagName).toBe("ARTICLE")
})

import { expect, it } from "vite-plus/test"
import { page } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
  resolveToken,
} from "../../../../tests/contract"
import BadgeDefault from "../../../../tests/fixtures/badge/default.svelte"
import BadgePolymorphic from "../../../../tests/fixtures/badge/polymorphic.svelte"
import { render } from "../../../../tests/render"

describeContract({ default: BadgeDefault, polymorphic: BadgePolymorphic }, ({ component }) => {
  it("Should render brand variant with brand color and mono attribute", () => {
    const brandColor = resolveToken("color", "--brand")
    render(component, { variant: "brand", mono: true })

    const badge = page.getByTestId("badge").element() as HTMLElement
    expect(badge.classList.contains("nds-badge")).toBe(true)
    expect(getComputedStyle(badge).color).toBe(brandColor)
    expect(Object.hasOwn(badge.dataset, "mono")).toBe(true)
  })

  it("Should render danger variant with danger color", () => {
    const dangerColor = resolveToken("color", "--danger")
    render(component, { variant: "danger" })

    const badge = page.getByTestId("badge").element()
    expect(getComputedStyle(badge).color).toBe(dangerColor)
  })

  it("Should support class, style, --style-props, and @attach", () => {
    const attachments: AttachmentLog = {}
    const mounted = render(component, { attachments })

    expectSvelteApi(page.getByTestId("badge").element(), "badge", attachments)

    mounted.unmount()
    expectAttachmentsCleared(["badge"], attachments)
  })
})

it("Should render custom element through render", () => {
  render(BadgePolymorphic)

  expect(page.getByTestId("badge").element().tagName).toBe("A")
})

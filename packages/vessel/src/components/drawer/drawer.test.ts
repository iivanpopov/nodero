import { expect, it } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import type { AttachmentLog } from "../../../tests/contract"
import {
  describeContract,
  expectAttachmentsCleared,
  expectSvelteApi,
} from "../../../tests/contract"
import DrawerDefault from "../../../tests/fixtures/drawer/default.svelte"
import DrawerPolymorphic from "../../../tests/fixtures/drawer/polymorphic.svelte"
import { render } from "../../../tests/render"
import { Drawer } from "../../index"

const TRIGGER_TEST_ID = "trigger"
const POPUP_TEST_ID = "popup"
const TITLE_TEST_ID = "title"
const DESCRIPTION_TEST_ID = "description"
const CLOSE_TEST_ID = "close"

const getDialog = () => {
  const el = document.querySelector<HTMLDialogElement>(`[data-testid="${POPUP_TEST_ID}"]`)
  if (!el) throw new Error("Drawer dialog element not found")
  return el
}

describeContract({ default: DrawerDefault, polymorphic: DrawerPolymorphic }, ({ component }) => {
  it("Should open as a modal, link labels, autofocus close, and update aria-expanded", async () => {
    render(component)
    const trigger = page.getByTestId(TRIGGER_TEST_ID)
    const popup = getDialog()
    const title = page.getByTestId(TITLE_TEST_ID).element()
    const description = page.getByTestId(DESCRIPTION_TEST_ID).element()

    expect(trigger.element().getAttribute("aria-expanded")).toBe("false")
    expect(trigger.element().getAttribute("aria-controls")).toBe(popup.id)
    expect(popup.getAttribute("aria-labelledby")).toBe(title.id)
    expect(popup.getAttribute("aria-describedby")).toBe(description.id)
    expect(popup.dataset.side).toBe("left")

    await trigger.click()
    await expect.poll(() => popup.open).toBe(true)
    expect(popup.matches(":modal")).toBe(true)
    await expect.poll(() => trigger.element().getAttribute("aria-expanded")).toBe("true")
    expect(document.activeElement).toBe(page.getByTestId(CLOSE_TEST_ID).element())
  })

  it("Should close smoothly on close button, Escape, and outside click", async () => {
    render(component)
    const trigger = page.getByTestId(TRIGGER_TEST_ID)
    const popup = getDialog()

    await trigger.click()
    await expect.poll(() => trigger.element().getAttribute("aria-expanded")).toBe("true")

    await page.getByTestId(CLOSE_TEST_ID).click()
    await expect.poll(() => popup.open).toBe(false)
    expect(trigger.element().getAttribute("aria-expanded")).toBe("false")

    await trigger.click()
    await expect.poll(() => trigger.element().getAttribute("aria-expanded")).toBe("true")

    await userEvent.keyboard("{Escape}")
    await expect.poll(() => popup.open).toBe(false)

    await trigger.click()
    await expect.poll(() => trigger.element().getAttribute("aria-expanded")).toBe("true")

    await userEvent.click(document.body, { position: { x: window.innerWidth - 10, y: 40 } })
    await expect.poll(() => popup.open).toBe(false)
  })

  it("Should open from the right side when side is right", async () => {
    render(component, { side: "right" })
    const trigger = page.getByTestId(TRIGGER_TEST_ID)
    const popup = getDialog()

    expect(popup.dataset.side).toBe("right")

    await trigger.click()
    await expect.poll(() => trigger.element().getAttribute("aria-expanded")).toBe("true")
    const sheet = popup.querySelector<HTMLElement>('[data-slot="sheet"]')
    expect(sheet).not.toBeNull()
    if (!sheet) throw new Error("Drawer sheet element not found")
    expect(sheet.getBoundingClientRect().right).toBeCloseTo(window.innerWidth, 0)

    await page.getByTestId(CLOSE_TEST_ID).click()
    await expect.poll(() => popup.open).toBe(false)
  })

  it("Should sync controlled bind:open and close cleanly on immediate Escape", async () => {
    render(component)
    const trigger = page.getByTestId(TRIGGER_TEST_ID)
    const popup = getDialog()

    await page.getByTestId("external-toggle").click()
    await expect.poll(() => popup.open).toBe(true)
    await expect.poll(() => trigger.element().getAttribute("aria-expanded")).toBe("true")

    await userEvent.keyboard("{Escape}")
    await expect.poll(() => popup.open).toBe(false)
  })

  it("Should support class, style, --style-props, and @attach on every part", async () => {
    const attachments: AttachmentLog = {}
    const mounted = render(component, { attachments })

    await page.getByTestId(TRIGGER_TEST_ID).click()
    await expect.poll(() => getDialog().open).toBe(true)

    const parts = [
      [TRIGGER_TEST_ID, "trigger"],
      [POPUP_TEST_ID, "popup"],
      [TITLE_TEST_ID, "title"],
      [DESCRIPTION_TEST_ID, "description"],
      [CLOSE_TEST_ID, "close"],
    ] as const

    parts.forEach(([testId, part]) => {
      expectSvelteApi(page.getByTestId(testId).element(), part, attachments)
    })

    mounted.unmount()
    expectAttachmentsCleared(
      parts.map(([, part]) => part),
      attachments,
    )
  })
})

it("Should render custom elements through render", () => {
  render(DrawerPolymorphic)

  expect(getDialog().classList.contains("vsl-drawer")).toBe(true)
  expect(page.getByTestId(TITLE_TEST_ID).element().tagName).toBe("H2")
  expect(page.getByTestId(DESCRIPTION_TEST_ID).element().tagName).toBe("DIV")
})

it("Should require Drawer context", () => {
  expect(() => render(Drawer.Trigger)).toThrow()
  expect(() => render(Drawer.Popup)).toThrow()
  expect(() => render(Drawer.Close)).toThrow()
})

import { expect, it, vi } from "vite-plus/test"
import { page, userEvent } from "vite-plus/test/browser"

import ComboboxBasic from "../../../../tests/fixtures/combobox/combobox-basic.svelte"
import ComboboxPolymorphic from "../../../../tests/fixtures/combobox/combobox-polymorphic.svelte"
import { render } from "../../../../tests/render"
import { Combobox } from "../../../index"

const TRIGGER_TEST_ID = "trigger"
const VALUE_TEST_ID = "value"
const CHEVRON_TEST_ID = "chevron"
const POPUP_TEST_ID = "popup"
const INPUT_TEST_ID = "input"
const CLEAR_TEST_ID = "clear"
const LIST_TEST_ID = "list"
const EMPTY_TEST_ID = "empty"
const GROUP_TEST_ID = "group"
const GROUP_LABEL_TEST_ID = "group-label"
const SEPARATOR_TEST_ID = "separator"

const getItemTestId = (value: string) => `item-${value}`
const getCheckTestId = (value: string) => `check-${value}`

it("Should render placeholder when no value is selected", () => {
  render(ComboboxBasic, { value: "" })
  const value = page.getByTestId(VALUE_TEST_ID).element()

  expect(value.textContent?.trim()).toBe("Select workspace")
  expect(Object.hasOwn(value.dataset, "placeholder")).toBe(true)
})

it("Should expose combobox semantics, group label relationship, and toggle open state", async () => {
  render(ComboboxBasic)
  const trigger = page.getByTestId(TRIGGER_TEST_ID)
  const popup = page.getByTestId(POPUP_TEST_ID)
  const value = page.getByTestId(VALUE_TEST_ID)
  const chevron = page.getByTestId(CHEVRON_TEST_ID)
  const list = page.getByTestId(LIST_TEST_ID).element()
  const group = page.getByTestId(GROUP_TEST_ID).element()
  const groupLabel = page.getByTestId(GROUP_LABEL_TEST_ID).element()

  expect(trigger.element().getAttribute("aria-haspopup")).toBe("listbox")
  expect(trigger.element().getAttribute("aria-expanded")).toBe("false")
  expect(trigger.element().getAttribute("aria-controls")).toBe(list.id)
  expect(value.element().textContent?.trim()).toBe("Alpha Team")
  expect(Object.hasOwn(value.element().dataset, "placeholder")).toBe(false)
  await expect.element(popup).not.toBeVisible()

  await trigger.click()
  await expect.element(popup).toBeVisible()
  expect(trigger.element().getAttribute("aria-expanded")).toBe("true")
  expect(document.activeElement).toBe(page.getByTestId(INPUT_TEST_ID).element())
  expect(list.getAttribute("role")).toBe("listbox")
  expect(list.getAttribute("aria-labelledby")).toBe(trigger.element().id)
  expect(group.getAttribute("role")).toBe("group")
  expect(group.getAttribute("aria-labelledby")).toBe(groupLabel.id)
  expect(page.getByTestId(SEPARATOR_TEST_ID).element().tagName).toBe("HR")
  expect(page.getByTestId(SEPARATOR_TEST_ID).element().getAttribute("aria-hidden")).toBe("true")
  await expect.element(page.getByTestId(getCheckTestId("alpha"))).toBeVisible()
  await expect.element(page.getByTestId(getCheckTestId("beta"))).not.toBeInTheDocument()
  await expect.poll(() => getComputedStyle(chevron.element()).rotate).toBe("-180deg")

  await userEvent.keyboard("{Escape}")
  await expect.element(popup).not.toBeVisible()
  expect(trigger.element().getAttribute("aria-expanded")).toBe("false")

  await trigger.click()
  await expect.element(popup).toBeVisible()
  await userEvent.click(document.body, { position: { x: 4, y: 4 } })
  await expect.element(popup).not.toBeVisible()
})

it("Should filter items by label and keywords, show empty state, clear, and reset on close", async () => {
  render(ComboboxBasic)
  const trigger = page.getByTestId(TRIGGER_TEST_ID)
  const input = page.getByTestId(INPUT_TEST_ID)

  await trigger.click()
  await input.fill("staging")

  await expect.element(page.getByTestId(getItemTestId("alpha"))).not.toBeVisible()
  await expect.element(page.getByTestId(getItemTestId("beta"))).toBeVisible()
  await expect.element(page.getByTestId(CLEAR_TEST_ID)).toBeVisible()
  await expect.element(page.getByTestId(EMPTY_TEST_ID)).not.toBeVisible()
  expect(page.getByTestId(EMPTY_TEST_ID).element().textContent?.trim()).toBe("")

  await input.fill("zzzz")
  await expect.element(page.getByTestId(EMPTY_TEST_ID)).toBeVisible()

  await page.getByTestId(CLEAR_TEST_ID).click()
  await expect.element(page.getByTestId(getItemTestId("alpha"))).toBeVisible()
  await expect.element(page.getByTestId(getItemTestId("beta"))).toBeVisible()
  expect(document.activeElement).toBe(input.element())

  await input.fill("beta")
  await userEvent.keyboard("{Escape}")
  await expect.element(page.getByTestId(POPUP_TEST_ID)).not.toBeVisible()

  await trigger.click()
  expect((input.element() as HTMLInputElement).value).toBe("")
  await expect.element(page.getByTestId(getItemTestId("alpha"))).toBeVisible()
})

it("Should navigate enabled options via aria-activedescendant and select with Enter", async () => {
  const onValueChange = vi.fn()
  const onSelectItem = vi.fn()
  render(ComboboxBasic, { onValueChange, onSelectItem })

  await page.getByTestId(TRIGGER_TEST_ID).click()
  const input = page.getByTestId(INPUT_TEST_ID).element()
  const alphaId = page.getByTestId(getItemTestId("alpha")).element().id
  const betaId = page.getByTestId(getItemTestId("beta")).element().id

  expect(input.getAttribute("aria-activedescendant")).toBe(alphaId)

  await userEvent.keyboard("{ArrowDown}")
  expect(input.getAttribute("aria-activedescendant")).toBe(betaId)
  expect(document.activeElement).toBe(input)

  await userEvent.keyboard("{ArrowDown}")
  expect(input.getAttribute("aria-activedescendant")).toBe(alphaId)

  await userEvent.keyboard("{ArrowUp}")
  expect(input.getAttribute("aria-activedescendant")).toBe(betaId)

  await userEvent.keyboard("{Home}")
  expect(input.getAttribute("aria-activedescendant")).toBe(alphaId)

  await userEvent.keyboard("{End}")
  expect(input.getAttribute("aria-activedescendant")).toBe(betaId)

  input.dispatchEvent(
    new KeyboardEvent("keydown", { key: "Enter", bubbles: true, isComposing: true }),
  )
  expect(onValueChange).not.toHaveBeenCalled()
  await expect.element(page.getByTestId(POPUP_TEST_ID)).toBeVisible()

  await userEvent.keyboard("{Enter}")
  expect(onSelectItem).toHaveBeenCalledWith("beta")
  expect(onValueChange).toHaveBeenCalledWith("beta")
  await expect.element(page.getByTestId(POPUP_TEST_ID)).not.toBeVisible()
  expect(page.getByTestId(VALUE_TEST_ID).element().textContent?.trim()).toBe("Beta Labs")
  expect(document.activeElement).toBe(page.getByTestId(TRIGGER_TEST_ID).element())
})

it("Should select on click, move indicator, and ignore disabled items", async () => {
  const onValueChange = vi.fn()
  const onSelectItem = vi.fn()
  render(ComboboxBasic, { onValueChange, onSelectItem })

  await page.getByTestId(TRIGGER_TEST_ID).click()
  await page.getByTestId(getItemTestId("gamma")).click({ force: true })
  expect(onValueChange).not.toHaveBeenCalled()
  expect(onSelectItem).not.toHaveBeenCalled()
  await expect.element(page.getByTestId(POPUP_TEST_ID)).toBeVisible()

  await page.getByTestId(getItemTestId("beta")).click()
  expect(onSelectItem).toHaveBeenCalledWith("beta")
  expect(onValueChange).toHaveBeenCalledWith("beta")
  await expect.element(page.getByTestId(POPUP_TEST_ID)).not.toBeVisible()

  await page.getByTestId(TRIGGER_TEST_ID).click()
  await expect.element(page.getByTestId(getCheckTestId("alpha"))).not.toBeInTheDocument()
  await expect.element(page.getByTestId(getCheckTestId("beta"))).toBeVisible()
})

it("Should render through the render snippet and merge props", async () => {
  render(ComboboxPolymorphic)
  const trigger = page.getByTestId(TRIGGER_TEST_ID)
  const triggerEl = trigger.element() as HTMLButtonElement
  const popupEl = page.getByTestId(POPUP_TEST_ID).element()
  const inputEl = page.getByTestId(INPUT_TEST_ID).element()
  const itemEl = page.getByTestId(getItemTestId("alpha")).element()

  expect(triggerEl.classList.contains("nds-button")).toBe(true)
  expect(triggerEl.classList.contains("nds-combobox-trigger")).toBe(true)
  expect(triggerEl.classList.contains("custom-trigger")).toBe(true)
  expect(triggerEl.style.letterSpacing).toBe("0.02em")
  expect(popupEl.classList.contains("nds-combobox-popup")).toBe(true)
  expect(popupEl.classList.contains("custom-popup")).toBe(true)
  expect(inputEl.classList.contains("nds-combobox-input")).toBe(true)
  expect(inputEl.classList.contains("custom-input")).toBe(true)
  expect(itemEl.classList.contains("nds-combobox-item")).toBe(true)
  expect(itemEl.classList.contains("custom-item")).toBe(true)

  await trigger.click()
  await expect.element(page.getByTestId(POPUP_TEST_ID)).toBeVisible()
})

it("Should require Combobox context", () => {
  expect(() => render(Combobox.Trigger)).toThrow()
  expect(() => render(Combobox.Popup)).toThrow()
  expect(() => render(Combobox.Input)).toThrow()
  expect(() => render(Combobox.Item, { value: "alpha" })).toThrow()
})

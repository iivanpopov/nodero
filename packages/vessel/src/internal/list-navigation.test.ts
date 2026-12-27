import { afterEach, expect, it } from "vite-plus/test"

import { moveListFocus } from "./list-navigation"

const createButtons = (count: number) => {
  const buttons = Array.from({ length: count }, (_, index) => {
    const button = document.createElement("button")
    button.textContent = `Item ${index + 1}`
    document.body.append(button)
    return button
  })
  return buttons
}

const dispatchKey = (key: string) => new KeyboardEvent("keydown", { key, cancelable: true })

afterEach(() => {
  document.body.innerHTML = ""
  document.documentElement.dir = ""
})

it("Should ignore navigation when the item list is empty", () => {
  const event = dispatchKey("ArrowDown")
  expect(moveListFocus(event, [])).toBe(false)
  expect(event.defaultPrevented).toBe(false)
})

it("Should ignore keys that do not match the active orientation", () => {
  const items = createButtons(3)
  items[0]?.focus()

  const verticalEvent = dispatchKey("ArrowRight")
  expect(moveListFocus(verticalEvent, items)).toBe(false)
  expect(verticalEvent.defaultPrevented).toBe(false)
  expect(document.activeElement).toBe(items[0])

  const horizontalEvent = dispatchKey("ArrowDown")
  expect(moveListFocus(horizontalEvent, items, { orientation: "horizontal" })).toBe(false)
  expect(horizontalEvent.defaultPrevented).toBe(false)
  expect(document.activeElement).toBe(items[0])
})

it("Should focus the first or last item when no item is currently focused", () => {
  const items = createButtons(3)

  const downEvent = dispatchKey("ArrowDown")
  expect(moveListFocus(downEvent, items)).toBe(true)
  expect(downEvent.defaultPrevented).toBe(true)
  expect(document.activeElement).toBe(items[0])

  items[0]?.blur()

  const upEvent = dispatchKey("ArrowUp")
  expect(moveListFocus(upEvent, items)).toBe(true)
  expect(upEvent.defaultPrevented).toBe(true)
  expect(document.activeElement).toBe(items[2])
})

it("Should wrap vertical navigation when loop is enabled", () => {
  const items = createButtons(3)
  items[2]?.focus()

  expect(moveListFocus(dispatchKey("ArrowDown"), items)).toBe(true)
  expect(document.activeElement).toBe(items[0])

  expect(moveListFocus(dispatchKey("ArrowUp"), items)).toBe(true)
  expect(document.activeElement).toBe(items[2])
})

it("Should clamp vertical navigation at boundaries when loop is disabled", () => {
  const items = createButtons(3)
  items[2]?.focus()

  expect(moveListFocus(dispatchKey("ArrowDown"), items, { loop: false })).toBe(true)
  expect(document.activeElement).toBe(items[2])

  items[0]?.focus()
  expect(moveListFocus(dispatchKey("ArrowUp"), items, { loop: false })).toBe(true)
  expect(document.activeElement).toBe(items[0])
})

it("Should jump to the first and last item on Home and End", () => {
  const items = createButtons(3)
  items[1]?.focus()

  const homeEvent = dispatchKey("Home")
  expect(moveListFocus(homeEvent, items)).toBe(true)
  expect(homeEvent.defaultPrevented).toBe(true)
  expect(document.activeElement).toBe(items[0])

  const endEvent = dispatchKey("End")
  expect(moveListFocus(endEvent, items)).toBe(true)
  expect(endEvent.defaultPrevented).toBe(true)
  expect(document.activeElement).toBe(items[2])
})

it("Should respect horizontal orientation in both LTR and RTL documents", () => {
  const items = createButtons(3)
  items[0]?.focus()

  expect(moveListFocus(dispatchKey("ArrowRight"), items, { orientation: "horizontal" })).toBe(true)
  expect(document.activeElement).toBe(items[1])

  expect(moveListFocus(dispatchKey("ArrowLeft"), items, { orientation: "horizontal" })).toBe(true)
  expect(document.activeElement).toBe(items[0])

  document.documentElement.dir = "rtl"

  expect(moveListFocus(dispatchKey("ArrowLeft"), items, { orientation: "horizontal" })).toBe(true)
  expect(document.activeElement).toBe(items[1])

  expect(moveListFocus(dispatchKey("ArrowRight"), items, { orientation: "horizontal" })).toBe(true)
  expect(document.activeElement).toBe(items[0])
})

it("Should keep focus on the only item in a single-item list", () => {
  const items = createButtons(1)
  items[0]?.focus()

  expect(moveListFocus(dispatchKey("ArrowDown"), items)).toBe(true)
  expect(document.activeElement).toBe(items[0])

  expect(moveListFocus(dispatchKey("ArrowUp"), items)).toBe(true)
  expect(document.activeElement).toBe(items[0])

  expect(moveListFocus(dispatchKey("Home"), items)).toBe(true)
  expect(document.activeElement).toBe(items[0])

  expect(moveListFocus(dispatchKey("End"), items)).toBe(true)
  expect(document.activeElement).toBe(items[0])
})

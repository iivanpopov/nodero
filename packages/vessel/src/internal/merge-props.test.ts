import { expect, it, vi } from "vite-plus/test"

import { mergeProps } from "./merge-props"

it("Should join inline styles with a semicolon when trailing semicolons are omitted", () => {
  expect(mergeProps({ style: "color: red" }, { style: "gap: 4px" }).style).toBe(
    "color: red; gap: 4px",
  )
  expect(mergeProps({ style: "color: red; " }, { style: " gap: 4px; " }).style).toBe(
    "color: red; gap: 4px",
  )
})

it("Should handle empty or missing inline styles cleanly", () => {
  expect(mergeProps({ style: "color: red;" }, { style: undefined }).style).toBe("color: red")
  expect(mergeProps({}, { style: "gap: 4px;" }).style).toBe("gap: 4px")
  expect(mergeProps({ style: "  " }, { style: "" }).style).toBeUndefined()
})

it("Should preserve internal event handlers when external handler is undefined", () => {
  const internalClick = vi.fn()
  const merged = mergeProps({ onclick: internalClick }, { onclick: undefined })

  expect(merged.onclick).toBe(internalClick)
})

it("Should preserve internal attributes when external value is undefined", () => {
  const merged = mergeProps({ type: "button" }, { type: undefined })

  expect(merged.type).toBe("button")
})

it("Should preserve symbol keys such as Svelte attachments", () => {
  const attachKey = Symbol("attach")
  const attachFn = vi.fn()
  const merged = mergeProps({ id: "dialog" }, { [attachKey]: attachFn }) as Record<
    PropertyKey,
    unknown
  >

  expect(merged[attachKey]).toBe(attachFn)
})

it("Should avoid wrapping class in an array when internal class is undefined", () => {
  expect(mergeProps({}, { class: "custom" }).class).toBe("custom")
  expect(mergeProps({ class: "base" }, { class: undefined }).class).toBe("base")
  expect(mergeProps({ class: "base" }, { class: "custom" }).class).toStrictEqual(["base", "custom"])
})

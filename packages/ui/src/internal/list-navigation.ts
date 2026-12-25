export interface ListNavigationOptions {
  orientation?: "vertical" | "horizontal"
  loop?: boolean
}

export const moveListFocus = (
  event: KeyboardEvent,
  items: readonly HTMLElement[],
  { orientation = "vertical", loop = true }: ListNavigationOptions = {},
): boolean => {
  if (items.length === 0) return false

  if (event.key === "Home") {
    event.preventDefault()
    items[0]?.focus()
    return true
  }

  if (event.key === "End") {
    event.preventDefault()
    items.at(-1)?.focus()
    return true
  }

  let forwardKey = "ArrowDown"
  let backwardKey = "ArrowUp"
  if (orientation === "horizontal") {
    const isRtl = document.documentElement.dir === "rtl"
    forwardKey = isRtl ? "ArrowLeft" : "ArrowRight"
    backwardKey = isRtl ? "ArrowRight" : "ArrowLeft"
  }

  let delta = 0
  if (event.key === forwardKey) delta = 1
  else if (event.key === backwardKey) delta = -1
  else return false

  event.preventDefault()

  const active = document.activeElement
  const currentIndex = active instanceof HTMLElement ? items.indexOf(active) : -1

  let nextIndex: number
  if (currentIndex === -1) {
    nextIndex = delta === 1 ? 0 : items.length - 1
  } else if (loop) {
    nextIndex = (currentIndex + delta + items.length) % items.length
  } else {
    nextIndex = Math.min(Math.max(currentIndex + delta, 0), items.length - 1)
  }

  items[nextIndex]?.focus()
  return true
}

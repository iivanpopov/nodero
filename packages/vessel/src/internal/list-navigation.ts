export interface ListNavigationOptions {
  orientation?: "vertical" | "horizontal"
  loop?: boolean
}

export const getNextListIndex = (
  event: KeyboardEvent,
  currentIndex: number,
  length: number,
  { orientation = "vertical", loop = true }: ListNavigationOptions = {},
): number | undefined => {
  if (length === 0) return

  if (event.key === "Home") {
    event.preventDefault()
    return 0
  }

  if (event.key === "End") {
    event.preventDefault()
    return length - 1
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
  else return

  event.preventDefault()

  if (currentIndex === -1) {
    return delta === 1 ? 0 : length - 1
  }

  if (loop) {
    return (currentIndex + delta + length) % length
  }

  return Math.min(Math.max(currentIndex + delta, 0), length - 1)
}

export const moveListFocus = (
  event: KeyboardEvent,
  items: readonly HTMLElement[],
  options: ListNavigationOptions = {},
): boolean => {
  const active = document.activeElement
  const currentIndex = active instanceof HTMLElement ? items.indexOf(active) : -1
  const nextIndex = getNextListIndex(event, currentIndex, items.length, options)
  if (nextIndex === undefined) return false

  items[nextIndex]?.focus()
  return true
}

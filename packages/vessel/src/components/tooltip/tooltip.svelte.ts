import { createContext } from "svelte"

import type { TooltipPlacement } from "./types"
import { isPopoverActive, PopoverRootState } from "../popover/popover.svelte"

export interface TooltipRootStateOptions {
  readonly id: () => string
  readonly hideDelay: () => number
}

export class TooltipRootState {
  private readonly options: TooltipRootStateOptions
  private hideTimer: ReturnType<typeof setTimeout> | undefined

  readonly popover: PopoverRootState
  text = $state("")
  placement = $state<TooltipPlacement>("top")

  constructor(options: TooltipRootStateOptions) {
    this.options = options
    this.popover = new PopoverRootState({
      id: options.id,
      mode: () => "hint",
    })
  }

  show(
    target: HTMLButtonElement,
    content: string,
    placement: TooltipPlacement = "top",
    previousFocus?: EventTarget | null,
  ): void {
    if (isPopoverActive(target, previousFocus) || isDialogActive(target, previousFocus)) return
    this.clearHideTimer()
    this.text = content
    this.placement = placement
    this.popover.show(target)
  }

  hide(target: HTMLElement): void {
    if (this.popover.source !== target) return
    this.clearHideTimer()
    this.hideTimer = setTimeout(this.popover.hide, this.options.hideDelay())
  }

  hideImmediately(target: HTMLElement): void {
    if (this.popover.source !== target) return
    this.clearHideTimer()
    this.popover.hide()
  }

  clearHideTimer(): void {
    clearTimeout(this.hideTimer)
    this.hideTimer = undefined
  }
}

const isDialogActive = (trigger: HTMLElement, previousFocus?: EventTarget | null): boolean => {
  const commandFor = trigger.getAttribute("commandfor")
  if (!commandFor) return false
  const target = trigger.ownerDocument.querySelector(`#${commandFor}`)
  if (!(target instanceof HTMLDialogElement)) return false
  // WHY: Focus can return to the trigger after its dialog has already closed.
  return target.open || (previousFocus instanceof Node && target.contains(previousFocus))
}

export const [getTooltipContext, setTooltipContext] = createContext<TooltipRootState>()

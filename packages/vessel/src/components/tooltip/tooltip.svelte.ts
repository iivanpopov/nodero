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
      onOpenChange: (open) => {
        if (!open) this.clearHideTimer()
      },
    })
  }

  show(
    target: HTMLButtonElement,
    content: string,
    placement: TooltipPlacement = "top",
    previousFocus?: EventTarget | null,
  ): void {
    if (isPopoverActive(target, previousFocus)) return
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

  clearHideTimer(): void {
    clearTimeout(this.hideTimer)
    this.hideTimer = undefined
  }
}

export const [getTooltipContext, setTooltipContext] = createContext<TooltipRootState>()

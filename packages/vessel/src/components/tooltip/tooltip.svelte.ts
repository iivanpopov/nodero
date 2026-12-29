import { createContext } from "svelte"

import type { TooltipPlacement } from "./types"

export interface TooltipRootStateOptions {
  readonly id: () => string
  readonly hideDelay: () => number
}

export class TooltipRootState {
  private readonly options: TooltipRootStateOptions
  private hideTimer: ReturnType<typeof setTimeout> | null = null

  popup = $state<HTMLElement>()
  open = $state(false)
  text = $state("")
  placement = $state<TooltipPlacement>("top")
  activeTrigger: HTMLElement | null = null

  constructor(options: TooltipRootStateOptions) {
    this.options = options
  }

  get id(): string {
    return this.options.id()
  }

  clearHideTimer(): void {
    if (this.hideTimer !== null) {
      clearTimeout(this.hideTimer)
      this.hideTimer = null
    }
  }

  show(target: HTMLElement, content: string, preferredPlacement?: TooltipPlacement): void {
    this.clearHideTimer()
    const popup = this.popup
    if (!popup?.isConnected) return

    const nextPlacement: TooltipPlacement = preferredPlacement ?? "top"
    const wasOpen = popup.matches(":popover-open")
    const changedTrigger = this.activeTrigger !== target

    this.activeTrigger = target
    this.text = content
    this.placement = nextPlacement
    this.open = true

    popup.dataset.placement = nextPlacement

    if (wasOpen && changedTrigger) {
      popup.hidePopover()
      popup.showPopover({ source: target })
    } else if (!wasOpen) {
      popup.showPopover({ source: target })
    }
  }

  hide(target: HTMLElement): void {
    if (this.activeTrigger && this.activeTrigger !== target) return
    this.clearHideTimer()
    this.hideTimer = setTimeout(() => {
      this.hideTimer = null
      this.open = false
      this.activeTrigger = null
      if (this.popup?.isConnected && this.popup.matches(":popover-open")) {
        this.popup.hidePopover()
      }
    }, this.options.hideDelay())
  }

  handleToggle(isOpen: boolean): void {
    if (!isOpen) {
      this.clearHideTimer()
      this.open = false
      this.activeTrigger = null
    }
  }

  dispose(): void {
    this.clearHideTimer()
  }
}

export const [getTooltipContext, setTooltipContext] = createContext<TooltipRootState>()

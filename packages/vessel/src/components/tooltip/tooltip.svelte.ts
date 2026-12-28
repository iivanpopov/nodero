import { createContext } from "svelte"

import type { TooltipPlacement } from "./types"

export interface TooltipRootStateOptions {
  readonly id: () => string
  readonly hideDelay: () => number
  readonly offset: () => number
}

export class TooltipRootState {
  private readonly options: TooltipRootStateOptions
  private hideTimer: ReturnType<typeof setTimeout> | null = null

  popup = $state<HTMLElement>()
  open = $state(false)
  gliding = $state(false)
  text = $state("")
  placement = $state<TooltipPlacement>("top")
  x = $state(0)
  y = $state(0)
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

    const rect = target.getBoundingClientRect()
    const offset = this.options.offset()
    const nextPlacement: TooltipPlacement = preferredPlacement ?? (rect.top < 44 ? "bottom" : "top")
    const nextX = rect.left + rect.width / 2
    const nextY = nextPlacement === "bottom" ? rect.bottom + offset : rect.top - offset
    const wasOpen = popup.matches(":popover-open")
    const isMoving = wasOpen && this.activeTrigger !== null && this.activeTrigger !== target

    this.activeTrigger = target
    this.text = content
    this.placement = nextPlacement
    this.x = nextX
    this.y = nextY
    this.gliding = isMoving
    this.open = true

    popup.style.setProperty("--tooltip-x", `${nextX}px`)
    popup.style.setProperty("--tooltip-y", `${nextY}px`)
    popup.dataset.placement = nextPlacement

    if (isMoving) {
      popup.dataset.gliding = ""
    } else {
      delete popup.dataset.gliding
    }

    if (!wasOpen) {
      popup.showPopover()
    }
  }

  hide(target: HTMLElement): void {
    if (this.activeTrigger && this.activeTrigger !== target) return
    this.clearHideTimer()
    this.hideTimer = setTimeout(() => {
      this.hideTimer = null
      this.open = false
      this.gliding = false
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
      this.gliding = false
      this.activeTrigger = null
    }
  }

  dispose(): void {
    this.clearHideTimer()
  }
}

export const [getTooltipContext, setTooltipContext] = createContext<TooltipRootState>()

import { createContext } from "svelte"

import type { PopoverMode } from "./types"

export interface PopoverRootStateOptions {
  readonly id: () => string
  readonly mode: () => PopoverMode
}

export class PopoverRootState {
  private readonly options: PopoverRootStateOptions
  open = $state(false)
  popup?: HTMLElement
  trigger?: HTMLElement
  customTriggerId = $state<string>()
  source: Element | null = null

  constructor(options: PopoverRootStateOptions) {
    this.options = options
  }

  get id(): string {
    return this.options.id()
  }

  get triggerId(): string {
    return this.customTriggerId ?? `${this.id}-trigger`
  }

  get mode(): PopoverMode {
    return this.options.mode()
  }

  show = (source = this.trigger): void => {
    const popup = this.popup
    if (!popup?.isConnected) return
    if (popup.matches(":popover-open")) {
      if (!source || source === this.source) return
      // WHY: Changing the implicit anchor requires reopening the native popover.
      popup.hidePopover()
    }
    popup.showPopover({ source })
    // WHY: A trigger can lose hover before the browser dispatches toggle.
    this.source = popup.matches(":popover-open") ? (source ?? null) : null
  }

  hide = (): void => {
    const popup = this.popup
    if (popup?.matches(":popover-open")) popup.hidePopover()
  }

  toggle = (source?: HTMLElement): void => {
    if (this.popup?.matches(":popover-open")) this.hide()
    else this.show(source)
  }

  handleToggle(event: ToggleEvent): void {
    this.open = event.newState === "open"
    this.source = this.open ? event.source : null
  }
}

export const [getPopoverContext, setPopoverContext] = createContext<PopoverRootState>()

export const isPopoverActive = (trigger: HTMLButtonElement, previousFocus?: EventTarget | null) => {
  const popup = trigger.popoverTargetElement
  if (!popup) return false
  // WHY: Focus can return to the trigger after its popover has already closed.
  return (
    popup.matches(":popover-open") ||
    (previousFocus instanceof Node && popup.contains(previousFocus))
  )
}

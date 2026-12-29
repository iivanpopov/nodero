import { createContext } from "svelte"

import type { PopoverMode } from "./types"

export interface PopoverRootStateOptions {
  readonly id: () => string
  readonly mode: () => PopoverMode
  readonly open?: () => boolean
  readonly setOpen?: (open: boolean) => void
  readonly onOpenChange?: (open: boolean) => void
}

export class PopoverRootState {
  private readonly options: PopoverRootStateOptions
  private internalOpen = $state(false)
  popup = $state<HTMLElement>()
  trigger = $state<HTMLElement>()
  customTriggerId = $state<string>()
  source = $state<Element | null>(null)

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

  get open(): boolean {
    return this.options.open?.() ?? this.internalOpen
  }

  private update(open: boolean, source: Element | null): void {
    this.source = open ? source : null
    if (this.open === open) return
    if (this.options.setOpen) this.options.setOpen(open)
    else this.internalOpen = open
    this.options.onOpenChange?.(open)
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
    this.update(popup.matches(":popover-open"), source ?? null)
  }

  hide = (): void => {
    const popup = this.popup
    if (popup?.matches(":popover-open")) popup.hidePopover()
    this.update(false, null)
  }

  toggle = (source?: HTMLElement): void => {
    if (this.popup?.matches(":popover-open")) this.hide()
    else this.show(source)
  }

  sync(): void {
    const popup = this.popup
    if (!popup || this.open === popup.matches(":popover-open")) return
    if (this.open) this.show()
    else this.hide()
  }

  handleToggle(event: ToggleEvent): void {
    this.update(event.newState === "open", event.source)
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

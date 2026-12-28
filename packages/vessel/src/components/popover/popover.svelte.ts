import { createContext } from "svelte"

import type { PopoverMode } from "./types"

export interface PopoverRootStateOptions {
  readonly id: () => string
  readonly mode: () => PopoverMode
  readonly open?: () => boolean
  readonly setOpen?: (open: boolean) => void
}

export class PopoverRootState {
  private readonly options: PopoverRootStateOptions
  private internalOpen = $state(false)
  popup = $state<HTMLElement>()
  customTriggerId = $state<string>()
  openByKeyboard = false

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
    return this.options.open ? this.options.open() : this.internalOpen
  }

  set open(next: boolean) {
    if (this.options.setOpen) {
      this.options.setOpen(next)
    } else {
      this.internalOpen = next
    }
  }
}

export const [getPopoverContext, setPopoverContext] = createContext<PopoverRootState>()

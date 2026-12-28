import { createContext } from "svelte"

import type { DrawerSide } from "./types"

export interface DrawerRootStateOptions {
  readonly id: () => string
  readonly side: () => DrawerSide
  readonly open: () => boolean
  readonly setOpen: (open: boolean) => void
}

export class DrawerRootState {
  private readonly options: DrawerRootStateOptions

  dialog = $state<HTMLDialogElement>()
  scroller = $state<HTMLElement>()
  sheet = $state<HTMLElement>()

  constructor(options: DrawerRootStateOptions) {
    this.options = options
  }

  get id(): string {
    return this.options.id()
  }

  get side(): DrawerSide {
    return this.options.side()
  }

  get open(): boolean {
    return this.options.open()
  }

  setOpen = (next: boolean) => {
    this.options.setOpen(next)
  }

  show = () => {
    if (!this.dialog || this.dialog.open) return
    this.dialog.showModal()
    if (this.scroller) {
      const targetLeft = this.side === "left" ? 0 : this.scroller.offsetWidth
      this.scroller.scrollTo({ left: targetLeft, behavior: "auto" })
    } else {
      this.setOpen(true)
    }
  }

  close = () => {
    if (!this.dialog?.open) return
    if (this.scroller) {
      const scroller = this.scroller
      const dialog = this.dialog
      const targetLeft = this.side === "left" ? scroller.scrollWidth - scroller.clientWidth : 0
      const finishClose = () => {
        if (dialog.open) dialog.close()
        this.setOpen(false)
      }
      if (Math.abs(scroller.scrollLeft - targetLeft) < 1) {
        finishClose()
        return
      }
      scroller.addEventListener(
        "scrollend",
        () => {
          if (Math.abs(scroller.scrollLeft - targetLeft) < 1) finishClose()
        },
        { once: true },
      )
      scroller.scrollTo({ left: targetLeft, behavior: "auto" })
    } else {
      this.dialog.close()
      this.setOpen(false)
    }
  }
}

export const [getDrawerContext, setDrawerContext] = createContext<DrawerRootState>()

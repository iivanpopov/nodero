import { createContext } from "svelte"

import type { PopoverMode } from "./types"

export interface PopoverContext {
  readonly id: string
  readonly triggerId: string
  readonly mode: PopoverMode
  isOpen: boolean
  openByKeyboard: boolean
}

export const [getPopoverContext, setPopoverContext] = createContext<PopoverContext>()

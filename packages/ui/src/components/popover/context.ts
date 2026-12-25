import { createContext } from "svelte"

import type { PopoverMode } from "./types"

export interface PopoverContext {
  readonly id: string
  readonly triggerId: string
  readonly titleId: string
  readonly descriptionId: string
  readonly mode: PopoverMode
  hasTitle: boolean
  hasDescription: boolean
  isOpen: boolean
  openByKeyboard: boolean
}

export const [getPopoverContext, setPopoverContext] = createContext<PopoverContext>()

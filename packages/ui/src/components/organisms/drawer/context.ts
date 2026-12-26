import { createContext } from "svelte"

import type { DrawerSide } from "./types"

export interface DrawerContext {
  readonly id: string
  readonly side: DrawerSide
  readonly isOpen: boolean
  setOpenState: (open: boolean) => void
  open: () => void
  close: () => void
  registerHandlers: (handlers: { open: () => void; close: () => void }) => () => void
}

export const [getDrawerContext, setDrawerContext] = createContext<DrawerContext>()

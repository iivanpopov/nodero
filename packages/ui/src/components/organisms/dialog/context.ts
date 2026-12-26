import { createContext } from "svelte"

import type { DialogClosedBy } from "./types"

export interface DialogContext {
  readonly id: string
  readonly closedby: DialogClosedBy
}

export const [getDialogContext, setDialogContext] = createContext<DialogContext>()

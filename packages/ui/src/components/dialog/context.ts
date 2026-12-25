import { createContext } from "svelte"

import type { DialogClosedBy } from "./types"

export interface DialogContext {
  readonly id: string
  readonly titleId: string
  readonly descriptionId: string
  readonly closedby: DialogClosedBy
  hasTitle: boolean
  hasDescription: boolean
}

export const [getDialogContext, setDialogContext] = createContext<DialogContext>()

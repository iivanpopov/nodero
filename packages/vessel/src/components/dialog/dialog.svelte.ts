import { createContext } from "svelte"

import type { DialogClosedBy } from "./types"

export interface DialogRootStateOptions {
  readonly id: () => string
  readonly closedby: () => DialogClosedBy
}

export class DialogRootState {
  private readonly options: DialogRootStateOptions

  constructor(options: DialogRootStateOptions) {
    this.options = options
  }

  get id(): string {
    return this.options.id()
  }

  get closedby(): DialogClosedBy {
    return this.options.closedby()
  }
}

export const [getDialogContext, setDialogContext] = createContext<DialogRootState>()

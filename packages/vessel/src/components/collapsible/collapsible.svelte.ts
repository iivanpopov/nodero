import { createContext } from "svelte"

export interface CollapsibleRootStateOptions {
  readonly open: () => boolean
}

export class CollapsibleRootState {
  private readonly options: CollapsibleRootStateOptions

  constructor(options: CollapsibleRootStateOptions) {
    this.options = options
  }

  get open(): boolean {
    return this.options.open()
  }
}

export const [getCollapsibleContext, setCollapsibleContext] = createContext<CollapsibleRootState>()

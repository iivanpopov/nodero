import { createContext } from "svelte"

export interface TabsRootStateOptions {
  readonly idPrefix: string
  readonly value: () => string
  readonly setValue: (value: string) => void
}

export class TabsRootState {
  private readonly options: TabsRootStateOptions

  constructor(options: TabsRootStateOptions) {
    this.options = options
  }

  get value(): string {
    return this.options.value()
  }

  select(next: string): void {
    this.options.setValue(next)
  }

  tabId(value: string): string {
    return `${this.options.idPrefix}-tab-${value}`
  }

  panelId(value: string): string {
    return `${this.options.idPrefix}-panel-${value}`
  }
}

export const [getTabsContext, setTabsContext] = createContext<TabsRootState>()

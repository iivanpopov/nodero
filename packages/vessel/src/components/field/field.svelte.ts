import { createContext } from "svelte"
import { SvelteSet } from "svelte/reactivity"

export interface FieldRootStateOptions {
  readonly controlId: () => string
  readonly invalid: () => boolean
  readonly disabled: () => boolean
}

export class FieldRootState {
  private readonly options: FieldRootStateOptions
  private readonly descriptionIds = new SvelteSet<string>()
  private readonly errorIds = new SvelteSet<string>()
  customControlId = $state<string>()

  constructor(options: FieldRootStateOptions) {
    this.options = options
  }

  get controlId(): string {
    return this.customControlId ?? this.options.controlId()
  }

  get invalid(): boolean {
    return this.options.invalid() || this.errorIds.size > 0
  }

  get disabled(): boolean {
    return this.options.disabled()
  }

  getDescribedBy = (external?: string | null): string | undefined => {
    const ids = new Set<string>()
    if (external) {
      for (const token of external.split(/\s+/)) {
        if (token) ids.add(token)
      }
    }
    for (const id of this.descriptionIds) ids.add(id)
    for (const id of this.errorIds) ids.add(id)
    return ids.size > 0 ? [...ids].join(" ") : undefined
  }

  registerDescription = (id: string) => {
    this.descriptionIds.add(id)
  }

  unregisterDescription = (id: string) => {
    this.descriptionIds.delete(id)
  }

  registerError = (id: string) => {
    this.errorIds.add(id)
  }

  unregisterError = (id: string) => {
    this.errorIds.delete(id)
  }
}

export const [getFieldContext, setFieldContext] = createContext<FieldRootState>()

import { createContext } from "svelte"

export interface FieldContext {
  readonly controlId: string
  readonly errorId: string
  readonly invalid: boolean
  readonly disabled: boolean
  hasError: boolean
}

export const [getFieldContext, setFieldContext] = createContext<FieldContext>()

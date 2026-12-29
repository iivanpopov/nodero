import type { HTMLInputAttributes } from "svelte/elements"

export type CheckboxState = boolean | "indeterminate"

export type CheckboxProps = Omit<HTMLInputAttributes, "type" | "checked" | "indeterminate"> & {
  checked?: CheckboxState
}

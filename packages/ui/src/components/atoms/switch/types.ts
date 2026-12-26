import type { HTMLInputAttributes } from "svelte/elements"

export type SwitchProps = Omit<HTMLInputAttributes, "type" | "role">

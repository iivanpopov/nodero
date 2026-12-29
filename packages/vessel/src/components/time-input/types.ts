import type { Snippet } from "svelte"
import type { HTMLAttributes, HTMLButtonAttributes, HTMLInputAttributes } from "svelte/elements"

import type { PolymorphicProps } from "../../internal/types"
import type { PopoverAlign, PopoverMode, PopoverSide } from "../popover/types"

export type TimeInputPart = "hour" | "minute"
export type TimeInputMode = PopoverMode
export type TimeInputSide = PopoverSide
export type TimeInputAlign = PopoverAlign

export interface TimeInputRootProps {
  id?: string
  mode?: TimeInputMode
  value?: string
  disabled?: boolean
  readonly?: boolean
  onValueChange?: (value: string) => void
  children?: Snippet
}

export type TimeInputInputProps = Omit<
  HTMLInputAttributes,
  "size" | "type" | "value" | "children"
> &
  PolymorphicProps

export type TimeInputTriggerProps = HTMLButtonAttributes & PolymorphicProps

export type TimeInputPopupProps = HTMLAttributes<HTMLDivElement> &
  PolymorphicProps & {
    side?: TimeInputSide
    align?: TimeInputAlign
  }

export type TimeInputListProps = HTMLAttributes<HTMLDivElement> &
  PolymorphicProps & {
    part: TimeInputPart
  }

export type TimeInputOptionProps = Omit<HTMLButtonAttributes, "value"> &
  PolymorphicProps & {
    value: string
  }

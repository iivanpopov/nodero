import type { Snippet } from "svelte"
import type { HTMLAttributes, HTMLButtonAttributes, HTMLInputAttributes } from "svelte/elements"

import type { PolymorphicProps } from "../../internal/types"
import type { PopoverMode, PopoverPopupProps } from "../popover/types"

export type {
  PopoverAlign as ComboboxAlign,
  PopoverMode as ComboboxMode,
  PopoverSide as ComboboxSide,
} from "../popover/types"

export interface ComboboxRootProps {
  id?: string
  mode?: PopoverMode
  value?: string
  open?: boolean
  onValueChange?: (value: string) => void
  onOpenChange?: (open: boolean) => void
  children?: Snippet
}

export type ComboboxTriggerProps = Omit<HTMLButtonAttributes, "popovertargetaction"> &
  PolymorphicProps

export type ComboboxValueProps = HTMLAttributes<HTMLSpanElement> &
  PolymorphicProps & {
    placeholder?: string
  }

export type ComboboxPopupProps = PopoverPopupProps

export type ComboboxInputProps = HTMLInputAttributes & PolymorphicProps

export type ComboboxListProps = HTMLAttributes<HTMLDivElement> & PolymorphicProps

export type ComboboxEmptyProps = HTMLAttributes<HTMLDivElement> & PolymorphicProps

export type ComboboxClearProps = HTMLButtonAttributes &
  PolymorphicProps & {
    label?: string
  }

export type ComboboxGroupProps = HTMLAttributes<HTMLDivElement> & PolymorphicProps

export type ComboboxGroupLabelProps = HTMLAttributes<HTMLDivElement> & PolymorphicProps

export type ComboboxItemProps = HTMLAttributes<HTMLDivElement> &
  PolymorphicProps & {
    value: string
    label?: string
    keywords?: readonly string[]
    disabled?: boolean
    onSelect?: (value: string) => void
  }

export type ComboboxItemIndicatorProps = HTMLAttributes<HTMLSpanElement> & PolymorphicProps

export type ComboboxSeparatorProps = HTMLAttributes<HTMLHRElement> & PolymorphicProps

import type { HTMLAttributes, HTMLButtonAttributes, HTMLInputAttributes } from "svelte/elements"

import type { PolymorphicProps } from "../../internal/types"

export type ColorPickerRootProps = HTMLAttributes<HTMLDivElement> &
  PolymorphicProps & {
    value?: string
    onValueChange?: (value: string) => void
  }

export type ColorPickerAreaProps = HTMLAttributes<HTMLDivElement> & PolymorphicProps

export type ColorPickerHueProps = Omit<
  HTMLInputAttributes,
  "type" | "min" | "max" | "step" | "value"
> &
  PolymorphicProps

export type ColorPickerInputProps = Omit<HTMLInputAttributes, "type" | "value"> & PolymorphicProps

export type ColorPickerSwatchProps = Omit<HTMLButtonAttributes, "value"> &
  PolymorphicProps & {
    value: string
  }

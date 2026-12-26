import type { Snippet } from "svelte"
import type { HTMLAttributes, HTMLLabelAttributes } from "svelte/elements"

import type { PolymorphicProps } from "../../../internal/types"
import type { InputProps } from "../../atoms/input/types"

export interface FieldRootProps extends HTMLAttributes<HTMLDivElement> {
  id?: string
  invalid?: boolean
  disabled?: boolean
  render?: Snippet<[Record<string, unknown>]>
  children?: Snippet
}

export type FieldLabelProps = HTMLLabelAttributes & PolymorphicProps

export type FieldControlProps = InputProps

export type FieldDescriptionProps = HTMLAttributes<HTMLParagraphElement> & PolymorphicProps

export type FieldErrorItem = string | { message?: string } | null | undefined

export type FieldErrorProps = HTMLAttributes<HTMLParagraphElement> &
  PolymorphicProps & {
    errors?: readonly FieldErrorItem[]
  }

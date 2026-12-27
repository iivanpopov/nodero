import type { HTMLAttributes, HTMLInputAttributes, HTMLLabelAttributes } from "svelte/elements"

import type { PolymorphicProps } from "../../internal/types"

export type FieldRootProps = HTMLAttributes<HTMLDivElement> &
  PolymorphicProps & {
    id?: string
    invalid?: boolean
    disabled?: boolean
  }

export type FieldLabelProps = HTMLLabelAttributes & PolymorphicProps

export type FieldControlProps = HTMLInputAttributes & PolymorphicProps

export type FieldDescriptionProps = HTMLAttributes<HTMLParagraphElement> & PolymorphicProps

export type FieldErrorItem = string | { message?: string } | null | undefined

export type FieldErrorProps = HTMLAttributes<HTMLParagraphElement> &
  PolymorphicProps & {
    errors?: readonly FieldErrorItem[]
  }

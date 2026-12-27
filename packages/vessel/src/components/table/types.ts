import type {
  HTMLAttributes,
  HTMLTableAttributes,
  HTMLTdAttributes,
  HTMLThAttributes,
} from "svelte/elements"

import type { PolymorphicProps } from "../../internal/types"

export type TableAlign = "start" | "end" | "center"

export type TableRootProps = HTMLAttributes<HTMLDivElement> &
  PolymorphicProps & {
    label?: string
    labelledby?: string
  }

export type TableContentProps = HTMLTableAttributes & PolymorphicProps

export type TableSectionProps = HTMLAttributes<HTMLTableSectionElement> & PolymorphicProps

export type TableRowProps = HTMLAttributes<HTMLTableRowElement> & PolymorphicProps

export type TableHeadProps = Omit<HTMLThAttributes, "align"> &
  PolymorphicProps & {
    align?: TableAlign
  }

export type TableCellProps = Omit<HTMLTdAttributes, "align"> &
  PolymorphicProps & {
    align?: TableAlign
  }

export type TableCaptionProps = HTMLAttributes<HTMLTableCaptionElement> & PolymorphicProps

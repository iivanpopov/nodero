import type { Snippet } from 'svelte'
import type { HTMLAttributes } from 'svelte/elements'

export type PolymorphicProps =
  | { children?: undefined; render?: Snippet<[HTMLAttributes<any>]> }
  | { children?: Snippet; render?: undefined }

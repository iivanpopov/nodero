import type { Snippet } from "svelte"

export type PolymorphicProps =
  | { children?: undefined; render?: Snippet<[Record<string, unknown>]> }
  | { children?: Snippet; render?: undefined }

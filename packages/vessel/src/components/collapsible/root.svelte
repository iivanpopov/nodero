<script lang="ts">
  import type { HTMLDetailsAttributes } from "svelte/elements"

  import type { CollapsibleRootProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { CollapsibleRootState, setCollapsibleContext } from "./collapsible.svelte"

  let { open = $bindable(false), render, children, ...external }: CollapsibleRootProps = $props()

  const state = new CollapsibleRootState({
    open: () => open,
  })

  setCollapsibleContext(state)

  const internal: HTMLDetailsAttributes = $derived({
    open,
    "data-open": open ? "" : undefined,
    ontoggle(event) {
      if (event.target !== event.currentTarget) return
      const details = event.currentTarget as HTMLDetailsElement
      open = details.open
      if (details.open !== open) {
        details.open = open
      }
    },
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <details {...merged}>
    {@render children?.()}
  </details>
{/if}

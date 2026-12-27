<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { ComboboxEmptyProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { getComboboxContext } from "./combobox.svelte"

  let { render, children, ...external }: ComboboxEmptyProps = $props()

  const ctx = getComboboxContext()

  const isEmpty = $derived(ctx.visibleCount === 0)

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    role: "status",
    class: "vsl-combobox-empty",
    hidden: !isEmpty || undefined,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <div {...merged}>
    {#if isEmpty}
      {@render children?.()}
    {/if}
  </div>
{/if}

<style>
  @layer vessel {
    :global(.vsl-combobox-empty[hidden]) {
      display: none;
    }
  }
</style>

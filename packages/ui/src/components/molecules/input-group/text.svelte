<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"
  import { mergeProps } from "@iivanpopov/vessel"

  import type { InputGroupTextProps } from "./types"

  let {
    mono = false,
    selectable = false,
    render,
    children,
    ...external
  }: InputGroupTextProps = $props()

  const internal: HTMLAttributes<HTMLSpanElement> = $derived({
    class: "nds-input-group-text",
    "data-mono": mono ? "" : undefined,
    "data-selectable": selectable ? "" : undefined,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <span {...merged}>
    {@render children?.()}
  </span>
{/if}

<style>
  @layer nds {
    :global {
      .nds-input-group-text {
        flex: 1;
        min-width: 0;
        padding-block: var(--spacing-sm);
        font-size: var(--typography-sm);
        line-height: 1.5;
        color: var(--foreground);
        word-break: break-all;

        &[data-mono] {
          font-family: var(--font-mono);
        }

        &[data-selectable] {
          user-select: all;
        }
      }
    }
  }
</style>

<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { FieldDescriptionProps } from "./types"
  import { mergeProps } from "../../../internal/merge-props"

  let { render, children, ...external }: FieldDescriptionProps = $props()

  const internal: HTMLAttributes<HTMLParagraphElement> = {
    class: "nds-field-description",
  }

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <p {...merged}>
    {@render children?.()}
  </p>
{/if}

<style>
  @layer nds {
    :global(.nds-field-description) {
      max-width: 60ch;
      font-size: var(--typography-sm);
      line-height: 1.5;
      letter-spacing: 0.01em;
      color: var(--muted-foreground);
      text-wrap: pretty;
    }
  }
</style>

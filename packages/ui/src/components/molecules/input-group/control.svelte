<script lang="ts">
  import type { HTMLInputAttributes } from "svelte/elements"
  import { mergeProps } from "@iivanpopov/vessel"

  import type { InputGroupControlProps } from "./types"

  let {
    value = $bindable(""),
    type = "text",
    render,
    ...external
  }: InputGroupControlProps = $props()

  const internal: HTMLInputAttributes = $derived({
    type,
    class: "nds-input-group-control",
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <input {...merged} bind:value />
{/if}

<style>
  @layer nds {
    :global {
      .nds-input-group-control {
        flex: 1;
        min-width: 0;
        padding-block: var(--spacing-xs);
        font: inherit;
        line-height: 1.5;
        color: var(--foreground);
        outline: none;
        background: transparent;
        border: 0;
        box-shadow: none;

        &::placeholder {
          color: var(--muted-foreground);
        }

        &:disabled {
          pointer-events: none;
        }

        &[aria-disabled="true"] {
          cursor: auto;
        }

        @media (pointer: coarse) {
          font-size: max(1rem, 1em);
        }
      }
    }
  }
</style>

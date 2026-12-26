<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { ComboboxClearProps } from "./types"
  import { mergeProps } from "../../../internal/merge-props"
  import { getComboboxContext } from "./context"

  let { render, children, onclick: externalClick, ...external }: ComboboxClearProps = $props()

  const ctx = getComboboxContext()

  const handleClick: NonNullable<ComboboxClearProps["onclick"]> = (event) => {
    ctx.query = ""
    document.querySelector<HTMLInputElement>(`#${CSS.escape(ctx.inputId)}`)?.focus()
    externalClick?.(event)
  }

  const internal: HTMLButtonAttributes = {
    type: "button",
    class: "nds-combobox-clear",
    "aria-label": "Clear search",
    onclick: handleClick,
  }

  let merged = $derived(mergeProps(internal, external))
</script>

{#if ctx.query.length > 0}
  {#if render}
    {@render render(merged)}
  {:else}
    <button {...merged}>
      {@render children?.()}
    </button>
  {/if}
{/if}

<style>
  @layer nds {
    :global(.nds-combobox-clear) {
      display: grid;
      flex-shrink: 0;
      place-items: center;
      min-inline-size: var(--control-sm);
      min-block-size: var(--control-sm);
      color: var(--muted-foreground);
      cursor: pointer;
      background: transparent;
      border: none;
      border-radius: var(--rounded-md);
      transition:
        color var(--transition-fast),
        background-color var(--transition-fast);

      &:hover {
        color: var(--foreground);
        background-color: var(--hover-subtle);
      }

      &:focus-visible {
        outline: 2px solid var(--border-highlight);
        outline-offset: -2px;
      }
    }
  }
</style>

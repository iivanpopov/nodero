<script module lang="ts">
  import type { HTMLButtonAttributes } from 'svelte/elements'

  import type { PolymorphicProps } from '../internal/types'

  export type ButtonProps = HTMLButtonAttributes & PolymorphicProps
</script>

<script lang="ts">
  import { mergeProps } from '../internal/mergeProps'

  let { render, children, ...external }: ButtonProps = $props()

  // aria disabled vs data disabled, how to handle disabled state, data variants, data size
  const internal: HTMLButtonAttributes = {
    type: 'button',
    class: 'nds-button',
  }

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <button {...merged}>
    {@render children?.()}
  </button>
{/if}

<style>
  @layer nds {
    :global(.nds-button) {
      color: red;
    }
  }
</style>

<script module lang="ts">
  import type { HTMLButtonAttributes } from 'svelte/elements'

  import type { PolymorphicProps } from '../internal/types'

  export type ButtonProps = HTMLButtonAttributes &
    PolymorphicProps & {
      variant?: 'fill'
      size?: 'md'
    }
</script>

<script lang="ts">
  import { mergeProps } from '../internal/mergeProps'

  let { render, children, variant = 'fill', size = 'md', ...external }: ButtonProps = $props()

  const internal: HTMLButtonAttributes = $derived({
    type: 'button',
    class: 'nds-button',
    'data-variant': variant,
    'data-size': size,
  })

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
      cursor: pointer;
      display: flex;
      justify-content: center;
      align-items: center;
      gap: var(--spacing-sm);
      text-decoration: none;
      font-size: 1rem;
      width: 100%;
      max-width: 24rem;
      padding: var(--spacing-md) var(--spacing-xl);
      border-radius: var(--rounded-md);
      border: 2px solid var(--foreground);
      background: var(--foreground);
      color: var(--background);

      transition:
        background 125ms ease-in,
        border 125ms ease-in,
        color 125ms ease-in;

      &:hover {
        background: none;
        border-color: var(--brand);
        color: var(--brand);
      }
    }
  }
</style>

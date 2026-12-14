<script module lang="ts">
  import type { HTMLButtonAttributes } from 'svelte/elements'

  import type { PolymorphicProps } from '../internal/types'

  export type ButtonProps = HTMLButtonAttributes &
    PolymorphicProps & {
      variant?: 'outline' | 'ghost'
      size?: 'md' | 'lg'
    }
</script>

<script lang="ts">
  import { mergeProps } from '../internal/mergeProps'

  let { render, children, variant = 'outline', size = 'md', ...external }: ButtonProps = $props()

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
      max-width: 18rem;
      padding: var(--spacing-sm) var(--spacing-lg);
      border-radius: var(--rounded-md);
      border: 1px solid transparent;
      background: transparent;
      color: var(--foreground);
      transition:
        color 0.15s,
        background-color 0.15s,
        border-color 0.15s;

      &[data-size='lg'] {
        padding: var(--spacing-md) var(--spacing-xl);
      }

      &[data-variant='outline'] {
        color: var(--foreground);
        border-color: var(--border);

        &:hover {
          border-color: var(--border-highlight);
        }
      }

      &[data-variant='ghost'] {
        color: var(--muted-foreground);

        &:hover,
        &[aria-current='page'],
        &[data-active] {
          color: var(--foreground);
        }

        &[aria-current='page'],
        &[data-active] {
          background-color: var(--surface);
        }
      }
    }
  }
</style>

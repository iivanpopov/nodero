<script module lang="ts">
  import type { HTMLButtonAttributes } from 'svelte/elements'

  import type { PolymorphicProps } from '../internal/types'

  export type IconButtonProps = HTMLButtonAttributes &
    PolymorphicProps & {
      variant?: 'outline' | 'ghost'
      size?: 'sm' | 'md' | 'lg'
    }
</script>

<script lang="ts">
  import { mergeProps } from '../internal/mergeProps'

  let { render, children, variant = 'ghost', size = 'md', ...external }: IconButtonProps = $props()

  const internal: HTMLButtonAttributes = $derived({
    type: 'button',
    class: 'nds-icon-button',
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
    :global(.nds-icon-button) {
      cursor: pointer;
      display: inline-grid;
      place-items: center;
      flex-shrink: 0;
      text-decoration: none;
      width: var(--control-md);
      height: var(--control-md);
      font-size: var(--icon-md);
      border-radius: var(--rounded-md);
      border: 1px solid transparent;
      background: transparent;
      color: var(--foreground);
      transition:
        color 0.15s,
        background-color 0.15s,
        border-color 0.15s;

      &[data-size='sm'] {
        width: var(--control-sm);
        height: var(--control-sm);
        font-size: var(--icon-sm);
      }

      &[data-size='lg'] {
        width: var(--control-lg);
        height: var(--control-lg);
        font-size: var(--icon-lg);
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

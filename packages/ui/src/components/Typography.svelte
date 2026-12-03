<script module lang="ts">
  import type { Snippet } from 'svelte'
  import type { SvelteHTMLElements } from 'svelte/elements'

  export type TypographyProps = SvelteHTMLElements['div'] & {
    children?: Snippet
    variant?: 'title' | 'heading' | 'body' | 'caption'
    muted?: boolean
  }
</script>

<script lang="ts">
  let { children, variant = 'body', muted = false, ...external }: TypographyProps = $props()
</script>

<div data-variant={variant} data-muted={muted || undefined} {...external}>
  {@render children?.()}
</div>

<style>
  @layer nds {
    [data-variant] {
      margin: 0;
      color: var(--foreground);
    }

    [data-variant='title'] {
      font-size: var(--typography-xl);
      font-weight: 400;
      line-height: 1.08;
      letter-spacing: -0.035em;
      text-wrap: balance;
    }

    [data-variant='heading'] {
      font-size: var(--typography-lg);
      font-weight: 500;
      line-height: 1.2;
      letter-spacing: -0.025em;
      text-wrap: balance;
    }

    [data-variant='body'] {
      font-size: var(--typography-md);
      font-weight: 400;
      line-height: 1.5;
      letter-spacing: -0.01em;
      text-wrap: pretty;
    }

    [data-variant='caption'] {
      font-size: var(--typography-sm);
      font-weight: 400;
      line-height: 1.4;
      letter-spacing: 0.01em;
    }

    [data-muted] {
      color: var(--muted-foreground);
    }
  }
</style>

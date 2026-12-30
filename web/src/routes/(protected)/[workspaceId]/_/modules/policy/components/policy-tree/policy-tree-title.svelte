<script lang="ts">
  import type { Snippet } from "svelte"

  interface Props {
    children: Snippet
  }

  let { children }: Props = $props()
</script>

<h5 class="title">
  {@render children()}
</h5>

<style>
  .title {
    margin: 0;
    font-size: var(--typography-sm);
    font-weight: 500;
    color: var(--foreground);
  }
</style>

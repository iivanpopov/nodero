<script lang="ts">
  import type { Snippet } from "svelte"

  import type { PolicyAdapter } from "../../lib/policy.ts"
  import { setPolicyTreeContext } from "./context.ts"

  interface Props {
    policy: PolicyAdapter
    children: Snippet
  }

  let { policy, children }: Props = $props()

  setPolicyTreeContext({
    get policy() {
      return policy
    },
  })
</script>

<section class="root">
  {@render children()}
</section>

<style>
  .root {
    --policy-chip-max-inline-size: 6.5rem;

    display: flex;
    flex-direction: column;
    gap: var(--spacing-sm);
    min-inline-size: 0;
    font-size: var(--typography-sm);
  }
</style>

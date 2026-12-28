<script lang="ts">
  import { Collapsible } from "@iivanpopov/vessel"

  import type { CollapsibleContentProps } from "./types"

  let { class: className, ...external }: CollapsibleContentProps = $props()
</script>

<Collapsible.Content {...external} class={["nds-collapsible-content", className]} />

<style>
  @layer nds {
    :global {
      .nds-collapsible-content {
        padding-block: var(--spacing-xs);

        &:empty {
          padding-block: 0;
        }
      }
    }
  }
</style>

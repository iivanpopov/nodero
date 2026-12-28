<script lang="ts">
  import { Collapsible } from "@iivanpopov/vessel"

  import type { CollapsibleRootProps } from "./types"

  let { open = $bindable(false), class: className, ...external }: CollapsibleRootProps = $props()
</script>

<Collapsible.Root {...external} class={["nds-collapsible", className]} bind:open />

<style>
  @layer nds {
    :global {
      .nds-collapsible {
        interpolate-size: allow-keywords;

        &::details-content {
          contain: layout;
          overflow: clip;
          transition:
            block-size var(--transition-fast) ease,
            content-visibility var(--transition-fast) ease allow-discrete;
        }

        &:not([open])::details-content {
          block-size: 0;
        }
      }

      @media (prefers-reduced-motion: reduce) {
        .nds-collapsible::details-content {
          transition: none;
        }
      }
    }
  }
</style>

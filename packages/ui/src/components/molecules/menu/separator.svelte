<script lang="ts">
  import { Menu as VesselMenu } from "@iivanpopov/vessel"

  import type { MenuSeparatorProps } from "./types"

  let { class: className, ...external }: MenuSeparatorProps = $props()
</script>

<VesselMenu.Separator {...external} class={["nds-menu-separator", className]} />

<style>
  @layer nds {
    :global(.nds-menu-separator) {
      height: 1px;
      margin: var(--spacing-xs) calc(var(--spacing-xs) * -1);
      background-color: var(--border);
      border: none;
    }
  }
</style>

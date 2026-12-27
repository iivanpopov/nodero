<script lang="ts">
  import { Menu as VesselMenu } from "@iivanpopov/vessel"

  import type { MenuLabelProps } from "./types"

  let { class: className, ...external }: MenuLabelProps = $props()
</script>

<VesselMenu.Label {...external} class={["nds-menu-label", className]} />

<style>
  @layer nds {
    :global(.nds-menu-label) {
      display: flex;
      flex-direction: column;
      gap: 2px;
      padding: var(--spacing-xs) var(--spacing-sm);
      font-size: var(--typography-sm);
      line-height: 1.5;
      color: var(--muted-foreground);
      letter-spacing: 0.01em;
    }
  }
</style>

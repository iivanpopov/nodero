<script lang="ts">
  import { Menu as VesselMenu } from "@iivanpopov/vessel"

  import type { MenuPopupProps } from "./types"

  import "../popover/popup.css"

  let { class: className, ...external }: MenuPopupProps = $props()
</script>

<VesselMenu.Popup {...external} class={["nds-popover-popup", "nds-menu-popup", className]} />

<style>
  @layer nds {
    :global {
      .nds-popover-popup.nds-menu-popup {
        gap: var(--spacing-xs);
        inline-size: min(12.5rem, calc(100dvw - 16px));
        min-inline-size: 11.875rem;
        padding: var(--spacing-xs);

        &:focus-visible {
          outline: none;
        }
      }
    }
  }
</style>

<script lang="ts">
  import { Drawer as VesselDrawer } from "@iivanpopov/vessel"

  import type { DrawerPopupProps } from "./types"

  let { class: className, ...external }: DrawerPopupProps = $props()
</script>

<VesselDrawer.Popup {...external} class={["nds-drawer", className]} />

<style>
  @layer nds {
    :global {
      .nds-drawer {
        &::backdrop {
          background: var(--backdrop);
        }

        & [data-slot="sheet"] {
          color: var(--foreground);
          text-align: start;
          background: var(--background);
        }

        &[data-side="left"] [data-slot="sheet"] {
          border-inline-end: 1px solid var(--border);
        }

        &[data-side="right"] [data-slot="sheet"] {
          border-inline-start: 1px solid var(--border);
        }
      }
    }
  }
</style>

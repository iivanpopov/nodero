<script lang="ts">
  import { Dialog as VesselDialog } from "@iivanpopov/vessel"

  import type { DialogDescriptionProps } from "./types"

  let { class: className, ...external }: DialogDescriptionProps = $props()
</script>

<VesselDialog.Description {...external} class={["nds-dialog-description", className]} />

<style>
  @layer nds {
    :global(.nds-dialog-description) {
      font-size: var(--typography-sm);
      font-weight: 400;
      line-height: 1.5;
      color: var(--muted-foreground);
      letter-spacing: 0.01em;
      text-wrap: pretty;
    }
  }
</style>

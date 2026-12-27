<script lang="ts">
  import { Popover as VesselPopover } from "@iivanpopov/vessel"

  import type { PopoverDescriptionProps } from "./types"

  let { class: className, ...external }: PopoverDescriptionProps = $props()
</script>

<VesselPopover.Description {...external} class={["nds-popover-description", className]} />

<style>
  @layer nds {
    :global(.nds-popover-description) {
      font-size: var(--typography-sm);
      font-weight: 400;
      line-height: 1.5;
      color: var(--muted-foreground);
      letter-spacing: 0.01em;
      text-wrap: pretty;
    }
  }
</style>

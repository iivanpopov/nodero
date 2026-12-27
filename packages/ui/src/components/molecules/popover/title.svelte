<script lang="ts">
  import { Popover as VesselPopover } from "@iivanpopov/vessel"

  import type { PopoverTitleProps } from "./types"

  let { class: className, ...external }: PopoverTitleProps = $props()
</script>

<VesselPopover.Title {...external} class={["nds-popover-title", className]} />

<style>
  @layer nds {
    :global(.nds-popover-title) {
      font-size: var(--typography-md);
      font-weight: 500;
      line-height: 1.5;
      color: var(--foreground);
      letter-spacing: -0.01em;
      text-wrap: balance;
    }
  }
</style>

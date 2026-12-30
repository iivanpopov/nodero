<script lang="ts">
  import { Dialog as VesselDialog } from "@iivanpopov/vessel"

  import type { DialogTitleProps } from "./types"

  let { class: className, ...external }: DialogTitleProps = $props()
</script>

<VesselDialog.Title {...external} class={["nds-dialog-title", className]} />

<style>
  @layer nds {
    :global(.nds-dialog-title) {
      font-size: var(--typography-dialog);
      font-weight: 500;
      line-height: 1.4;
      color: var(--foreground);
      letter-spacing: -0.01em;
      text-wrap: balance;
    }
  }
</style>

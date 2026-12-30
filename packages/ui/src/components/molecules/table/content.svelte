<script lang="ts">
  import { Table as VesselTable } from "@iivanpopov/vessel"

  import type { TableContentProps } from "./types"

  let { class: className, ...external }: TableContentProps = $props()
</script>

<VesselTable.Content {...external} class={["nds-table", className]} />

<style>
  @layer nds {
    :global(.nds-table) {
      font-size: var(--typography-sm);
    }
  }
</style>

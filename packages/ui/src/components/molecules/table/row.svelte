<script lang="ts">
  import { Table as VesselTable } from "@iivanpopov/vessel"

  import type { TableRowProps } from "./types"

  let { class: className, ...external }: TableRowProps = $props()
</script>

<VesselTable.Row {...external} class={["nds-table-row", className]} />

<style>
  @layer nds {
    :global {
      .nds-table-row {
        transition: background-color var(--transition-fast);
      }

      .nds-table-body .nds-table-row:hover {
        background-color: var(--hover-subtle);
      }
    }
  }
</style>

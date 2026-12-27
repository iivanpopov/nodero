<script lang="ts">
  import { Table as VesselTable } from "@iivanpopov/vessel"

  import type { TableCellProps } from "./types"

  let { class: className, ...external }: TableCellProps = $props()
</script>

<VesselTable.Cell {...external} class={["nds-table-cell", className]} />

<style>
  @layer nds {
    :global {
      .nds-table-cell {
        padding: var(--spacing-md) var(--spacing-lg);
        line-height: 1.4;
        vertical-align: middle;
        color: var(--foreground);
        text-align: start;

        &[data-align="center"] {
          text-align: center;
        }

        &[data-align="end"] {
          text-align: end;
        }
      }
    }
  }
</style>

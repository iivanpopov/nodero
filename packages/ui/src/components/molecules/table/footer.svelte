<script lang="ts">
  import { Table as VesselTable } from "@iivanpopov/vessel"

  import type { TableSectionProps } from "./types"

  let { class: className, ...external }: TableSectionProps = $props()
</script>

<VesselTable.Footer {...external} class={["nds-table-footer", className]} />

<style>
  @layer nds {
    :global {
      .nds-table-footer {
        font-size: var(--typography-sm);
        color: var(--muted-foreground);
      }

      .nds-table-footer tr > * {
        padding: var(--spacing-sm) var(--spacing-lg);
        border-block-start: 1px solid var(--border);
      }
    }
  }
</style>

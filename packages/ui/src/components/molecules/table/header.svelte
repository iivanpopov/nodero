<script lang="ts">
  import { Table as VesselTable } from "@iivanpopov/vessel"

  import type { TableSectionProps } from "./types"

  let { class: className, ...external }: TableSectionProps = $props()
</script>

<VesselTable.Header {...external} class={["nds-table-header", className]} />

<style>
  @layer nds {
    :global {
      .nds-table-header {
        position: sticky;
        inset-block-start: 0;
        z-index: 1;
        background-color: color-mix(in oklab, var(--surface) 72%, var(--background));
      }

      .nds-table-header tr > * {
        border-block-end: 1px solid var(--border);
      }
    }
  }
</style>

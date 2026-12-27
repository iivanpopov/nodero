<script lang="ts">
  import { Table as VesselTable } from "@iivanpopov/vessel"

  import type { TableSectionProps } from "./types"

  let { class: className, ...external }: TableSectionProps = $props()
</script>

<VesselTable.Body {...external} class={["nds-table-body", className]} />

<style>
  @layer nds {
    :global {
      .nds-table-body tr:not(:last-child) > * {
        border-block-end: 1px solid var(--border);
      }
    }
  }
</style>

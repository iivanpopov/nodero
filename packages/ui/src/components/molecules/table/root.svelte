<script lang="ts">
  import { Table as VesselTable } from "@iivanpopov/vessel"

  import type { TableRootProps } from "./types"

  let { class: className, ...external }: TableRootProps = $props()
</script>

<VesselTable.Root {...external} class={["nds-table-root", className]} />

<style>
  @layer nds {
    :global {
      .nds-table-root {
        container-type: inline-size;
        overflow: hidden;
        background-color: var(--surface);
        border: 1px solid var(--border);
        border-radius: var(--radius-lg);

        &:focus-visible {
          outline: none;
          border-color: var(--focus-border);
          box-shadow: var(--focus-ring);
        }
      }
    }
  }
</style>

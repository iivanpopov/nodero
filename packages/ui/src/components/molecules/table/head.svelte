<script lang="ts">
  import { Table as VesselTable } from "@iivanpopov/vessel"

  import type { TableHeadProps } from "./types"

  let { class: className, ...external }: TableHeadProps = $props()
</script>

<VesselTable.Head {...external} class={["nds-table-head", className]} />

<style>
  @layer nds {
    :global {
      .nds-table-head {
        padding: var(--spacing-sm) var(--spacing-lg);
        font-size: var(--typography-xs);
        font-weight: 500;
        line-height: 1.4;
        color: var(--subtle-foreground);
        text-align: start;
        text-transform: uppercase;
        letter-spacing: 0.05em;
        white-space: nowrap;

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

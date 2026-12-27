<script lang="ts">
  import { Table as VesselTable } from "@iivanpopov/vessel"

  import type { TableCaptionProps } from "./types"

  let { class: className, ...external }: TableCaptionProps = $props()
</script>

<VesselTable.Caption {...external} class={["nds-table-caption", className]} />

<style>
  @layer nds {
    :global {
      .nds-table-caption {
        position: absolute;
        inline-size: 1px;
        block-size: 1px;
        padding: 0;
        margin: -1px;
        overflow: hidden;
        white-space: nowrap;
        border: 0;
        clip-path: inset(50%);
      }
    }
  }
</style>

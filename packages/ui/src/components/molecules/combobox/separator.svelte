<script lang="ts">
  import { Combobox as VesselCombobox } from "@iivanpopov/vessel"

  import type { ComboboxSeparatorProps } from "./types"

  let { class: className, ...external }: ComboboxSeparatorProps = $props()
</script>

<VesselCombobox.Separator {...external} class={["nds-combobox-separator", className]} />

<style>
  @layer nds {
    :global(.nds-combobox-separator) {
      height: 1px;
      margin: var(--spacing-xs) calc(-1 * var(--spacing-xs));
      background-color: var(--border);
      border: none;
    }
  }
</style>

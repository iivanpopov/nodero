<script lang="ts">
  import { Combobox as VesselCombobox } from "@iivanpopov/vessel"

  import type { ComboboxGroupProps } from "./types"

  let { class: className, ...external }: ComboboxGroupProps = $props()
</script>

<VesselCombobox.Group {...external} class={["nds-combobox-group", className]} />

<style>
  @layer nds {
    :global(.nds-combobox-group) {
      display: flex;
      flex-direction: column;
      gap: var(--spacing-xs);
    }
  }
</style>

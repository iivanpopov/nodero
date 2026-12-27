<script lang="ts">
  import { Combobox as VesselCombobox } from "@iivanpopov/vessel"

  import type { ComboboxListProps } from "./types"

  let { class: className, ...external }: ComboboxListProps = $props()
</script>

<VesselCombobox.List {...external} class={["nds-combobox-list", className]} />

<style>
  @layer nds {
    :global(.nds-combobox-list) {
      display: flex;
      flex-direction: column;
      gap: var(--spacing-xs);
      max-height: 16rem;
      overflow-y: auto;
      overscroll-behavior: contain;
    }
  }
</style>

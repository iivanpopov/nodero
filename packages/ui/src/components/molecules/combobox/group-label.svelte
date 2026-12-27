<script lang="ts">
  import { Combobox as VesselCombobox } from "@iivanpopov/vessel"

  import type { ComboboxGroupLabelProps } from "./types"

  let { class: className, ...external }: ComboboxGroupLabelProps = $props()
</script>

<VesselCombobox.GroupLabel {...external} class={["nds-combobox-group-label", className]} />

<style>
  @layer nds {
    :global(.nds-combobox-group-label) {
      padding: var(--spacing-xs) var(--spacing-sm);
      font-size: var(--typography-sm);
      font-weight: 500;
      line-height: 1.5;
      color: var(--muted-foreground);
      letter-spacing: 0.01em;
    }
  }
</style>

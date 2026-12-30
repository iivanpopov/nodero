<script lang="ts">
  import { Combobox as VesselCombobox } from "@iivanpopov/vessel"

  import type { ComboboxTriggerProps } from "./types"

  let { class: className, ...external }: ComboboxTriggerProps = $props()
</script>

<VesselCombobox.Trigger {...external} class={["nds-combobox-trigger", className]} />

<style>
  @layer nds {
    :global(.nds-combobox-trigger [data-slot="combobox-chevron"]) {
      display: inline-flex;
      flex-shrink: 0;
      transition: rotate var(--transition-fast) ease;
    }

    :global(.nds-combobox-trigger[aria-expanded="true"] [data-slot="combobox-chevron"]) {
      rotate: -180deg;
    }

    @media (pointer: coarse) {
      :global(.nds-combobox-trigger.nds-button) {
        font-size: max(1rem, 1em);
      }
    }

    @media (prefers-reduced-motion: reduce) {
      :global(.nds-combobox-trigger [data-slot="combobox-chevron"]) {
        transition: none;
      }
    }
  }
</style>

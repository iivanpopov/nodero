<script lang="ts">
  import { Field as VesselField } from "@iivanpopov/vessel"

  import type { FieldLabelProps } from "./types"

  let { class: className, ...external }: FieldLabelProps = $props()
</script>

<VesselField.Label {...external} class={["nds-field-label", className]} />

<style>
  @layer nds {
    :global(.nds-field-label) {
      font-size: var(--typography-sm);
      font-weight: 500;
      line-height: 1.4;
      color: var(--label-foreground);
    }

    :global(.nds-field[data-disabled] .nds-field-label) {
      opacity: 0.5;
    }
  }
</style>

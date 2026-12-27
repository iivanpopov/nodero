<script lang="ts">
  import { Field as VesselField } from "@iivanpopov/vessel"

  import type { FieldErrorProps } from "./types"

  let { class: className, ...external }: FieldErrorProps = $props()
</script>

<VesselField.Error {...external} class={["nds-field-error", className]} />

<style>
  @layer nds {
    :global {
      .nds-field-error {
        font-size: var(--typography-sm);
        line-height: 1.4;
        color: var(--danger);

        &[hidden] {
          display: none;
        }
      }
    }
  }
</style>

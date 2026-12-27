<script lang="ts">
  import { Field as VesselField } from "@iivanpopov/vessel"

  import type { FieldRootProps } from "./types"

  let { class: className, ...external }: FieldRootProps = $props()
</script>

<VesselField.Root {...external} class={["nds-field", className]} />

<style>
  @layer nds {
    :global(.nds-field) {
      display: flex;
      flex-direction: column;
      gap: var(--spacing-xs);
    }
  }
</style>

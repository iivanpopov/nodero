<script lang="ts">
  import { Field as VesselField } from "@iivanpopov/vessel"

  import type { FieldDescriptionProps } from "./types"

  let { class: className, ...external }: FieldDescriptionProps = $props()
</script>

<VesselField.Description {...external} class={["nds-field-description", className]} />

<style>
  @layer nds {
    :global(.nds-field-description) {
      max-width: 60ch;
      font-size: var(--typography-sm);
      line-height: 1.5;
      color: var(--muted-foreground);
      letter-spacing: 0.01em;
      text-wrap: pretty;
    }
  }
</style>

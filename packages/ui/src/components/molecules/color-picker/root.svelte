<script lang="ts">
  import { ColorPicker } from "@iivanpopov/vessel"

  let {
    value = $bindable("#34d59a"),
    class: className,
    ...external
  }: ColorPicker.ColorPickerRootProps = $props()
</script>

<ColorPicker.Root {...external} class={["nds-color-picker", className]} bind:value />

<style>
  @layer nds {
    :global {
      .nds-color-picker {
        display: flex;
        flex-direction: column;
        gap: var(--spacing-sm);
        inline-size: 100%;
      }
    }
  }
</style>

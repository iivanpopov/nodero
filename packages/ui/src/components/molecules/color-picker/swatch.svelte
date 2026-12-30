<script lang="ts">
  import { ColorPicker } from "@iivanpopov/vessel"

  let { class: className, ...external }: ColorPicker.ColorPickerSwatchProps = $props()
</script>

<ColorPicker.Swatch {...external} class={["nds-color-picker-swatch", className]} />

<style>
  @layer nds {
    :global {
      .nds-color-picker-swatch {
        display: inline-flex;
        flex-shrink: 0;
        align-items: center;
        justify-content: center;
        inline-size: 1.5rem;
        block-size: 1.5rem;
        padding: 0;
        color: var(--muted-foreground);
        cursor: pointer;
        background-color: var(--color-picker-swatch, var(--surface));
        border: 1px solid var(--border);
        border-radius: var(--radius-full);

        &:hover {
          border-color: var(--border-strong);
        }

        &[aria-pressed="true"] {
          outline: 1px solid var(--foreground);
          outline-offset: 1px;
          border-color: var(--foreground);
        }

        &:focus-visible {
          outline: 2px solid transparent;
          box-shadow: var(--focus-ring);
        }
      }
    }
  }
</style>

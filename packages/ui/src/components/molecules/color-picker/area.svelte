<script lang="ts">
  import { ColorPicker } from "@iivanpopov/vessel"

  import "./color-picker.css"

  let { class: className, ...external }: ColorPicker.ColorPickerAreaProps = $props()
</script>

<ColorPicker.Area {...external} class={["nds-color-picker-area", className]} />

<style>
  @layer nds {
    :global {
      .nds-color-picker-area {
        position: relative;
        inline-size: 100%;
        block-size: 9rem;
        touch-action: none;
        cursor: crosshair;
        user-select: none;
        background:
          linear-gradient(to top, var(--color-picker-black), transparent),
          linear-gradient(to right, var(--color-picker-white), transparent), var(--color-picker-hue);
        border-radius: var(--radius-md);

        &::after {
          position: absolute;
          inset-block-start: var(--color-picker-y, 0%);
          inset-inline-start: var(--color-picker-x, 0%);
          inline-size: 0.875rem;
          block-size: 0.875rem;
          pointer-events: none;
          content: "";
          background-color: var(--color-picker-value);
          border: 2px solid var(--color-picker-white);
          border-radius: var(--radius-full);
          box-shadow: var(--color-picker-thumb-ring);
          translate: -50% -50%;
        }

        &:focus-visible {
          outline: 2px solid transparent;
          box-shadow: var(--focus-ring);
        }
      }
    }
  }
</style>

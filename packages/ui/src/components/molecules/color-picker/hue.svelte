<script lang="ts">
  import { ColorPicker } from "@iivanpopov/vessel"

  let { class: className, ...external }: ColorPicker.ColorPickerHueProps = $props()
</script>

<ColorPicker.Hue {...external} class={["nds-color-picker-hue", className]} />

<style>
  @layer nds {
    :global {
      .nds-color-picker-hue {
        --slider-track-size: 0.625rem;
        --slider-thumb-size: 1rem;

        inline-size: 100%;
        block-size: var(--slider-thumb-size);
        padding: 0;
        margin: 0;
        appearance: none;
        cursor: pointer;
        background: transparent;
        border: 0;

        &:focus-visible {
          outline: 2px solid var(--foreground);
          outline-offset: 3px;
          border-radius: var(--rounded-full);
        }

        &::-webkit-slider-runnable-track {
          block-size: var(--slider-track-size);
          background: var(--color-picker-hue-gradient);
          border-radius: var(--rounded-full);
        }

        &::-webkit-slider-thumb {
          inline-size: var(--slider-thumb-size);
          block-size: var(--slider-thumb-size);
          margin-block-start: calc((var(--slider-track-size) - var(--slider-thumb-size)) / 2);
          appearance: none;
          background-color: var(--color-picker-hue);
          border: 2px solid var(--color-picker-white);
          border-radius: var(--rounded-full);
          box-shadow: var(--color-picker-thumb-ring);
        }

        &::-moz-range-track {
          block-size: var(--slider-track-size);
          background: var(--color-picker-hue-gradient);
          border-radius: var(--rounded-full);
        }

        &::-moz-range-thumb {
          inline-size: var(--slider-thumb-size);
          block-size: var(--slider-thumb-size);
          background-color: var(--color-picker-hue);
          border: 2px solid var(--color-picker-white);
          border-radius: var(--rounded-full);
          box-shadow: var(--color-picker-thumb-ring);
        }
      }
    }
  }
</style>

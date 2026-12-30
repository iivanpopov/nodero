<script lang="ts">
  import { ColorPicker } from "@iivanpopov/vessel"

  let { class: className, ...external }: ColorPicker.ColorPickerInputProps = $props()
</script>

<ColorPicker.Input {...external} class={["nds-color-picker-input", className]} />

<style>
  @layer nds {
    :global {
      .nds-color-picker-input {
        inline-size: 100%;
        min-block-size: var(--control-sm);
        padding-inline: var(--spacing-sm);
        font-family: var(--font-mono);
        font-size: var(--typography-sm);
        color: var(--foreground);
        background-color: var(--control);
        border: 1px solid var(--border);
        border-radius: var(--radius-md);
        transition:
          border-color var(--transition-fast),
          background-color var(--transition-fast);

        &:hover:not(:disabled, [aria-disabled="true"], :focus-visible) {
          border-color: var(--border-strong);
        }

        &:focus,
        &:focus-visible {
          outline: 2px solid transparent;
          border-color: var(--border-strong);
          box-shadow: var(--focus-ring);
        }

        &[aria-invalid="true"] {
          border-color: var(--danger);
        }

        @media (pointer: coarse) {
          font-size: max(1rem, 1em);
        }
      }
    }
  }
</style>

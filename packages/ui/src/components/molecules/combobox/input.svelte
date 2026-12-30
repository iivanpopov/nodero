<script lang="ts">
  import { Combobox as VesselCombobox } from "@iivanpopov/vessel"

  import type { ComboboxInputProps } from "./types"

  let { class: className, ...external }: ComboboxInputProps = $props()
</script>

<VesselCombobox.Input {...external} class={["nds-combobox-input", className]} />

<style>
  @layer nds {
    :global {
      .nds-combobox-input {
        width: 100%;
        min-block-size: var(--control-sm);
        padding-inline: var(--spacing-sm);
        font: inherit;
        font-size: var(--typography-sm);
        line-height: 1.5;
        color: var(--foreground);
        background-color: var(--control);
        border: 1px solid var(--border);
        border-radius: var(--radius-md);
        transition:
          border-color var(--transition-fast),
          background-color var(--transition-fast);

        &::placeholder {
          color: var(--muted-foreground);
        }

        &:hover:not(:disabled, [aria-disabled="true"], :focus-visible) {
          border-color: var(--border-strong);
        }

        &:focus,
        &:focus-visible {
          outline: 2px solid transparent;
          border-color: var(--border-strong);
          box-shadow: var(--focus-ring);
        }

        &:user-invalid,
        &[aria-invalid="true"] {
          border-color: var(--danger);
        }

        &:disabled {
          pointer-events: none;
          opacity: 0.5;
        }

        &[aria-disabled="true"] {
          cursor: auto;
          opacity: 0.5;
        }

        @media (pointer: coarse) {
          font-size: max(1rem, 1em);
        }
      }
    }
  }
</style>

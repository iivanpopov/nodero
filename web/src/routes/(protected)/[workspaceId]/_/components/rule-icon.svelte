<script lang="ts">
  import type { IconDTO } from "#api"

  import { DEFAULT_RULE_ICON_BLEND_MODE } from "../constants/rule-icon.ts"

  interface Props {
    icon?: IconDTO | null
    size?: "sm" | "md" | "lg"
  }

  let { icon, size = "md" }: Props = $props()

  const valid = $derived(icon && /^[a-z0-9-]+$/.test(icon.name) ? icon : null)
  const blend = $derived(valid?.blend ?? DEFAULT_RULE_ICON_BLEND_MODE)
</script>

{#if valid?.collection === "logos" && !valid.color}
  <img
    src={`/icons/logos/${valid.name}.svg`}
    alt=""
    aria-hidden="true"
    class="icon"
    data-size={size}
    loading="lazy"
    decoding="async"
  />
{:else if valid?.collection === "logos" && valid.color && blend !== "mask"}
  <span
    class="icon"
    data-kind="tint"
    data-size={size}
    aria-hidden="true"
    style={`--icon: url("/icons/logos/${valid.name}.svg"); --icon-color: ${valid.color}; --icon-blend: ${blend};`}
  >
    <img src={`/icons/logos/${valid.name}.svg`} alt="" loading="lazy" decoding="async" />
  </span>
{:else if valid}
  <span
    class="icon"
    data-kind="mask"
    data-size={size}
    aria-hidden="true"
    style={`--icon: url("/icons/${valid.collection}/${valid.name}.svg");${valid.color ? ` --icon-color: ${valid.color};` : ""}`}
  ></span>
{/if}

<style>
  .icon {
    display: inline-block;
    flex-shrink: 0;
    inline-size: var(--icon-md);
    block-size: var(--icon-md);
    object-fit: contain;

    &[data-size="sm"] {
      inline-size: var(--icon-sm);
      block-size: var(--icon-sm);
    }

    &[data-size="lg"] {
      inline-size: 22px;
      block-size: 22px;
    }

    &[data-kind="mask"] {
      forced-color-adjust: none;
      background-color: var(--icon-color, currentColor);
      mask: var(--icon) no-repeat center / contain;
    }

    &[data-kind="tint"] {
      position: relative;
      isolation: isolate;

      img {
        display: block;
        inline-size: 100%;
        block-size: 100%;
        object-fit: contain;
        filter: grayscale(1);
      }

      &::after {
        position: absolute;
        inset: 0;
        content: "";
        background-color: var(--icon-color);
        mix-blend-mode: var(--icon-blend, hard-light);
        mask: var(--icon) no-repeat center / contain;
      }
    }
  }
</style>

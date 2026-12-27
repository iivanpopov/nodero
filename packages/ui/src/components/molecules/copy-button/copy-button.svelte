<script lang="ts" module>
  let lastAnnouncement = ""
</script>

<script lang="ts">
  import { isAriaDisabled } from "@iivanpopov/vessel"

  import IconCopy from "~icons/hugeicons/copy-01"
  import IconCheck from "~icons/hugeicons/tick-02"

  import type { CopyButtonProps } from "./types"
  import { IconButton } from "../../atoms/icon-button"

  let {
    value,
    variant = "ghost",
    size = "sm",
    label = "Copy",
    copiedLabel = "Copied",
    failedLabel = "Copy failed",
    timeout = 2000,
    class: className,
    render,
    children,
    copied,
    onclick: externalClick,
    ...external
  }: CopyButtonProps = $props()

  let status = $state<"idle" | "copied" | "failed">("idle")
  let statusText = $state("")
  let timer: ReturnType<typeof setTimeout> | undefined

  let ariaDisabled = $derived(isAriaDisabled(external["aria-disabled"]))

  const announce = (ok: boolean) => {
    if (timer) clearTimeout(timer)
    status = "idle"
    statusText = ""

    let message = ok ? copiedLabel : failedLabel
    if (message === lastAnnouncement) {
      message += "\u00A0"
    }
    lastAnnouncement = message

    status = ok ? "copied" : "failed"
    queueMicrotask(() => {
      statusText = message
    })

    timer = setTimeout(() => {
      status = "idle"
      statusText = ""
      timer = undefined
    }, timeout)
  }

  const copyValue = async () => {
    if (!value) return
    try {
      await navigator.clipboard.writeText(value)
      announce(true)
    } catch {
      announce(false)
    }
  }

  $effect(() => () => {
    if (timer) clearTimeout(timer)
  })

  const handleClick: NonNullable<CopyButtonProps["onclick"]> = (event) => {
    if (ariaDisabled) return
    externalClick?.(event)
    if (!event.defaultPrevented) {
      void copyValue()
    }
  }
</script>

<span class="nds-copy">
  {#if render}
    <IconButton
      {...external}
      {variant}
      {size}
      class={["nds-copy-button", className]}
      data-copied={status === "copied" ? "" : undefined}
      data-failed={status === "failed" ? "" : undefined}
      aria-label={external["aria-label"] ?? label}
      onclick={handleClick}
      {render}
    />
  {:else}
    <IconButton
      {...external}
      {variant}
      {size}
      class={["nds-copy-button", className]}
      data-copied={status === "copied" ? "" : undefined}
      data-failed={status === "failed" ? "" : undefined}
      aria-label={external["aria-label"] ?? label}
      onclick={handleClick}
    >
      {#if status === "copied"}
        {#if copied}
          {@render copied()}
        {:else}
          <IconCheck />
        {/if}
      {:else if children}
        {@render children()}
      {:else}
        <IconCopy />
      {/if}
    </IconButton>
  {/if}
  <span
    class="nds-copy-tip"
    role="status"
    data-open={status !== "idle" ? "" : undefined}
    data-failed={status === "failed" ? "" : undefined}
  >
    {statusText}
  </span>
</span>

<style>
  @layer nds {
    :global(.nds-copy) {
      position: relative;
      display: inline-flex;
      flex-shrink: 0;
      align-items: center;
    }

    :global(.nds-copy-button) {
      &[data-copied] {
        color: var(--brand);
      }

      &[data-failed] {
        color: var(--danger);
      }
    }

    :global(.nds-copy-tip) {
      position: absolute;
      inset-block-end: calc(100% + 6px);
      inset-inline-start: 50%;
      z-index: 10;
      padding: 0.25rem 0.5rem;
      font-size: var(--typography-sm);
      line-height: 1.2;
      color: var(--foreground);
      white-space: nowrap;
      pointer-events: none;
      background-color: var(--surface);
      border: 1px solid var(--border);
      border-radius: var(--rounded-md);
      box-shadow: var(--shadow-overlay);
      opacity: 0;
      translate: -50% 4px;
      transition:
        opacity var(--transition-fast),
        translate var(--transition-fast);

      &[data-open] {
        opacity: 1;
        translate: -50% 0;
      }

      &[data-failed] {
        color: var(--danger);
        border-color: var(--danger-border);
      }
    }

    @media (prefers-reduced-motion: reduce) {
      :global(.nds-copy-tip) {
        translate: -50% 0;
        transition: opacity var(--transition-fast);
      }
    }
  }
</style>

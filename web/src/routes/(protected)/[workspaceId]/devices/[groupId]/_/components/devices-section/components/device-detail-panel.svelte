<script lang="ts">
  import { createDebounce, createField } from "@iivanpopov/arcana"
  import { Badge, CopyButton, Field, IconButton, InputGroup, Spinner } from "@nodero/ui"
  import { createMutation } from "@tanstack/svelte-query"
  import { untrack } from "svelte"

  import IconCancel from "~icons/hugeicons/cancel-01"

  import type { DeviceDTO } from "#api"
  import { patchApiV1WorkspacesWorkspaceIdDeviceGroupsGroupIdDevicesIdMutationOptions } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"
  import {
    PolicyTree,
    devicePolicy,
  } from "#routes/(protected)/[workspaceId]/_/modules/policy/index.ts"
  import { deviceNoteSchema } from "#routes/(protected)/[workspaceId]/devices/_/lib/device-group-schema.ts"

  import { formatFullDateTime, formatRelativeTime } from "../lib/format-device.ts"
  import DeleteDeviceDialog from "./delete-device-dialog.svelte"

  interface Props {
    workspaceId: number
    device: DeviceDTO
    nowMs: number
    onClose: () => void
    onUpdated: (workspaceId: number, groupId: number) => Promise<void> | void
    onDeleted: (workspaceId: number, groupId: number, deletedId: number) => Promise<void> | void
  }

  let { workspaceId, device, nowMs, onClose, onUpdated, onDeleted }: Props = $props()

  // WHY: Remounted via {#key selectedDevice.id} so initialValue captures this device once.
  const noteField = createField({
    initialValue: untrack(() => device.note),
    schema: deviceNoteSchema,
  })

  const updateDeviceMutation = createMutation(() =>
    patchApiV1WorkspacesWorkspaceIdDeviceGroupsGroupIdDevicesIdMutationOptions(),
  )

  let savedMessage = $state("")
  let inFlightCount = $state(0)
  const headingText = $derived(device.note || "Unnamed device")

  const persistNote = async (
    targetWorkspaceId: number,
    targetGroupId: number,
    targetId: number,
  ) => {
    const result = await noteField.validate()
    if (!result.valid) return

    inFlightCount += 1
    const updated = await toResult(
      updateDeviceMutation.mutateAsync({
        path: {
          workspace_id: targetWorkspaceId,
          group_id: targetGroupId,
          id: targetId,
        },
        body: { note: result.value },
      }),
    )
    inFlightCount -= 1

    if (!updated.ok) {
      noteField.setError(formatApiError(updated.error, "Failed to update device note."))
      return
    }

    if (!saveNote.isPending && noteField.value.trim() === updated.data.note) {
      noteField.reset(updated.data.note)
      savedMessage = "Saved"
    }
    await onUpdated(targetWorkspaceId, targetGroupId)
  }

  const saveNote = createDebounce(persistNote, 500)
  const isSaving = $derived(saveNote.isPending || inFlightCount > 0)

  const handleNoteInput = () => {
    savedMessage = ""
    saveNote.run(workspaceId, device.device_group_id, device.id)
  }

  $effect(() => () => saveNote.flush())
</script>

<div class="root">
  <div class="header">
    <div class="heading">
      <h4 class="title">{headingText}</h4>
      <Badge variant={device.status === "online" ? "primary" : "default"}>
        {device.status === "online" ? "Online" : "Offline"}
      </Badge>
    </div>

    <IconButton variant="ghost" size="sm" aria-label="Close device details" onclick={onClose}>
      <IconCancel />
    </IconButton>
  </div>

  <div class="body">
    <div class="form">
      <Field.Root invalid={noteField.isInvalid}>
        <div class="heading">
          <Field.Label class="label">Note</Field.Label>
          {#if isSaving}
            <span class="notice" role="status">
              <Spinner size="sm" />
              Saving…
            </span>
          {:else if savedMessage}
            <span class="notice" data-tone="success" role="status">{savedMessage}</span>
          {/if}
        </div>
        <Field.Control name="note" placeholder="Add a note…" maxlength={255}>
          {#snippet render(controlProps)}
            <textarea
              {...controlProps}
              class={[controlProps.class, "textarea"]}
              rows={2}
              bind:value={noteField.value}
              {@attach noteField.attach}
              oninput={handleNoteInput}
              onblur={saveNote.flush}
            ></textarea>
          {/snippet}
        </Field.Control>
        <Field.Error errors={noteField.errors} />
      </Field.Root>
    </div>

    <dl class="meta">
      <div class="item">
        <dt class="label">Device ID</dt>
        <dd class="value">
          <InputGroup.Root aria-label="Device ID">
            <InputGroup.Text class="uuid">
              {#snippet render(props)}
                <code {...props}>{device.device_id}</code>
              {/snippet}
            </InputGroup.Text>
            <InputGroup.Addon align="end">
              <CopyButton value={device.device_id} variant="ghost" size="sm" label="Copy ID" />
            </InputGroup.Addon>
          </InputGroup.Root>
        </dd>
      </div>

      <div class="grid">
        <div class="item">
          <dt class="label">Last heartbeat</dt>
          <dd class="value">
            {#if device.last_heartbeat_at}
              <time datetime={device.last_heartbeat_at}>
                {formatRelativeTime(device.last_heartbeat_at, nowMs)}
              </time>
              <span class="caption">{formatFullDateTime(device.last_heartbeat_at)}</span>
            {:else}
              <span class="muted">Never</span>
            {/if}
          </dd>
        </div>

        <div class="item">
          <dt class="label">Registered</dt>
          <dd class="value">
            <time datetime={device.created_at}>{formatFullDateTime(device.created_at)}</time>
          </dd>
        </div>
      </div>
    </dl>

    <PolicyTree.Root policy={devicePolicy(workspaceId, device.id)}>
      <PolicyTree.Title>Rule groups</PolicyTree.Title>
      <PolicyTree.List />
    </PolicyTree.Root>
    <div class="footer">
      <DeleteDeviceDialog {workspaceId} {device} {onDeleted} />
    </div>
  </div>
</div>

<style>
  .root {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-lg);
    min-width: 0;
  }

  .header {
    display: flex;
    gap: var(--spacing-sm);
    align-items: flex-start;
    justify-content: space-between;
  }

  .heading {
    display: flex;
    flex-wrap: wrap;
    gap: var(--spacing-sm);
    align-items: center;
    min-width: 0;
  }

  .title {
    min-width: 0;
    font-size: var(--typography-sm);
    font-weight: 600;
    line-height: 1.4;
    color: var(--foreground);
    overflow-wrap: anywhere;
  }

  .body {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-lg);
  }

  .form {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);

    .heading {
      justify-content: space-between;
    }

    :global(.label) {
      font-size: var(--typography-sm);
      font-weight: 500;
      color: var(--muted-foreground);
    }

    :global(.textarea) {
      width: 100%;
      min-block-size: 2lh;
      max-block-size: 8lh;
      height: auto;
      padding: var(--spacing-xs) var(--spacing-sm);
      field-sizing: content;
      resize: none;
    }
  }

  .notice {
    display: inline-flex;
    gap: var(--spacing-xs);
    align-items: center;
    font-size: var(--typography-sm);
    color: var(--muted-foreground);

    &[data-tone="success"] {
      color: var(--brand);
    }
  }

  .meta {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-md);

    :global(.uuid) {
      overflow: hidden;
      text-overflow: ellipsis;
      font-size: var(--typography-sm);
      white-space: nowrap;
    }
  }

  .item {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    min-inline-size: 0;
  }

  .grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
  }

  .label {
    font-size: var(--typography-sm);
    font-weight: 500;
    color: var(--muted-foreground);
  }

  .value {
    display: flex;
    flex-direction: column;
    gap: 2px;
    font-size: var(--typography-sm);
    color: var(--foreground);
  }

  .caption {
    font-size: 0.75rem;
    color: var(--muted-foreground);
  }

  .muted {
    color: var(--muted-foreground);
  }

  .footer {
    display: flex;
    justify-content: flex-start;
    padding-block-start: var(--spacing-md);
    border-block-start: 1px solid var(--border);
  }
</style>

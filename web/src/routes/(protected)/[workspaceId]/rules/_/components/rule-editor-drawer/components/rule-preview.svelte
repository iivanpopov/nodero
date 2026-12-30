<script lang="ts">
  import { Spinner } from "@nodero/ui"

  import type {
    PostApiV1WorkspacesWorkspaceIdRulesPreviewBody,
    PostApiV1WorkspacesWorkspaceIdRulesPreviewStatus200,
  } from "#api"
  import { postApiV1WorkspacesWorkspaceIdRulesPreview } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"

  interface Props {
    workspaceId: number
    open: boolean
    body: PostApiV1WorkspacesWorkspaceIdRulesPreviewBody
  }

  let { workspaceId, open, body }: Props = $props()

  let preview = $state<PostApiV1WorkspacesWorkspaceIdRulesPreviewStatus200 | null>(null)
  let previewError = $state("")
  let isPending = $state(false)

  const loadPreview = async (
    previewWorkspaceId: number,
    requestBody: PostApiV1WorkspacesWorkspaceIdRulesPreviewBody,
    signal: AbortSignal,
  ) => {
    const result = await toResult(
      postApiV1WorkspacesWorkspaceIdRulesPreview({
        path: { workspace_id: previewWorkspaceId },
        body: requestBody,
        signal,
      }),
    )
    if (signal.aborted) return

    isPending = false
    if (result.ok) {
      preview = result.data
    } else {
      preview = null
      previewError = formatApiError(result.error, "Invalid rule pattern.")
    }
  }

  $effect(() => {
    const requestBody = body
    const { path, publisher, hash } = requestBody.condition
    const canPreview =
      path?.pattern.trim() ||
      publisher?.publisher.trim() ||
      (hash?.hash.trim() && hash.file_name.trim())

    previewError = ""
    if (!open || !canPreview) {
      preview = null
      isPending = false
      return
    }

    isPending = true
    const id = workspaceId
    const controller = new AbortController()
    const timer = setTimeout(() => void loadPreview(id, requestBody, controller.signal), 250)

    return () => {
      clearTimeout(timer)
      controller.abort()
    }
  })
</script>

<div class="preview">
  <div class="heading">
    <span class="label">Expanded preview</span>
    {#if isPending}
      <Spinner size="sm" />
    {:else if preview?.rules?.length}
      <span class="count">{preview.rules.length} / {preview.max_count}</span>
    {/if}
  </div>

  {#if previewError}
    <p class="error" role="alert">{previewError}</p>
  {:else if !preview?.rules?.length}
    <p class="caption">Enter a condition to preview compiled AppLocker rules.</p>
  {:else}
    <ul class="list">
      {#each preview.rules as compiled (compiled.uuid)}
        <li class="item">
          <code class="code">
            {#if compiled.condition.path}
              {compiled.condition.path.pattern}
            {:else if compiled.condition.publisher}
              {compiled.condition.publisher.publisher} | {compiled.condition.publisher.product} |
              {compiled.condition.publisher.binary}
            {:else if compiled.condition.hash}
              {compiled.condition.hash.algorithm}:{compiled.condition.hash.hash} ({
                compiled.condition.hash.file_name
              })
            {/if}
          </code>
        </li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  .preview {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    padding: var(--spacing-sm);
    background-color: var(--background);
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
  }

  .heading {
    display: flex;
    gap: var(--spacing-xs);
    align-items: center;
    justify-content: space-between;
  }

  .label {
    font-size: var(--typography-sm);
    font-weight: 500;
    line-height: 1.4;
    color: var(--label-foreground);
  }

  .count {
    font-size: var(--typography-sm);
    font-variant-numeric: tabular-nums;
    color: var(--muted-foreground);
  }

  .caption {
    margin: 0;
    font-size: var(--typography-sm);
    color: var(--muted-foreground);
  }

  .list {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    max-block-size: 10rem;
    padding: 0;
    margin: 0;
    overflow-y: auto;
    list-style: none;
  }

  .list > .item {
    display: block;
    min-inline-size: 0;
  }

  .code {
    display: block;
    overflow: hidden;
    text-overflow: ellipsis;
    font-family: var(--font-mono);
    font-size: var(--typography-sm);
    color: var(--foreground);
    white-space: nowrap;
  }

  .error {
    margin: 0;
    font-size: var(--control-font);
    color: var(--danger);
  }
</style>

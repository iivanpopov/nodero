import * as v from "valibot"

export const workspaceNameSchema = v.pipe(
  v.string(),
  v.trim(),
  v.minLength(1, "Enter a workspace name."),
  v.maxLength(128, "Workspace name must be 128 characters or fewer."),
)

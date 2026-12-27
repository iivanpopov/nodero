import * as v from "valibot"

export const deviceGroupNameSchema = v.pipe(
  v.string(),
  v.trim(),
  v.minLength(1, "Enter a device group name."),
  v.maxLength(128, "Device group name must be 128 characters or fewer."),
)

export const apiKeyNoteSchema = v.pipe(
  v.string(),
  v.trim(),
  v.maxLength(255, "Note must be 255 characters or fewer."),
)

export const deviceNoteSchema = v.pipe(
  v.string(),
  v.trim(),
  v.maxLength(255, "Note must be 255 characters or fewer."),
)

import type { Workspace } from "../../playwright/session"

export const DESIGN = {
  id: 1,
  name: "Design",
  created_at: "2026-01-01T00:00:00Z",
} satisfies Workspace
export const ENGINEERING = {
  id: 2,
  name: "Engineering",
  created_at: "2026-01-02T00:00:00Z",
} satisfies Workspace
export const RENAMED_DESIGN = { ...DESIGN, name: "Product" }

export const HOME_URL = "/"
export const DESIGN_URL = "/1"
export const ENGINEERING_URL = "/2"
export const DESIGN_SETTINGS_URL = "/1/settings"
export const ENGINEERING_SETTINGS_URL = "/2/settings"
export const REDIRECT_ENTRY_URLS = [HOME_URL, "/999"]

export const SWITCH_BUTTON_NAME = "Switch workspace"
export const CREATE_BUTTON_NAME = "Create workspace"
export const CONFIRM_CREATE_BUTTON_NAME = "Create"
export const DELETE_BUTTON_NAME = "Delete workspace"
export const CONFIRM_DELETE_BUTTON_NAME = "Delete"
export const SAVE_BUTTON_NAME = "Save"
export const SETTINGS_LINK_NAME = "Workspace settings"
export const NAME_LABEL = "Name"
export const OPEN_MENU_BUTTON_NAME = "Open menu"
export const NAVIGATION_DIALOG_NAME = "Navigation"
export const MOBILE_VIEWPORT = { width: 390, height: 840 }

export const TAKEN_NAME = "Taken"
export const RENAME_ERROR = "Already taken (Request ID: test-123)"
export const LOAD_ERROR = "503: List failed (Request ID: test-456)"

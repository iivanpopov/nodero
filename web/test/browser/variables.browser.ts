import { expect, test } from "@playwright/test"

import { mockSession, mockWorkspaces } from "../playwright/session"
import { mockResponse } from "../playwright/utils"
import { DESIGN } from "./workspaces/constants"

test.beforeEach(async ({ page }) => {
  await mockSession(page)
  await mockWorkspaces(page, [DESIGN])
  await mockResponse(page, {
    path: "/api/v1/workspaces/1/variables",
    body: {
      builtins: [],
      variables: [{ id: 1, name: "dirs", values: ["Chrome.exe"], ref_count: 0 }],
    },
  })
  await page.goto("/1/variables")
})

test("Should focus the first editable field on each opening of the variable editor", async ({
  page,
}) => {
  const editor = page.getByRole("dialog")
  const name = editor.getByRole("textbox", { name: "Name" })
  const values = editor.getByRole("textbox", { name: "Values (one per line)" })

  const edit = async () => {
    await page.getByRole("button", { name: "Edit dirs" }).click()
    await expect(name).toBeDisabled()
    await expect(values).toBeFocused()
    await expect(values).toHaveValue("Chrome.exe")
    await expect(page.getByRole("tooltip")).toBeHidden()
    await page.keyboard.press("Escape")
    await expect(editor).toBeHidden()
  }

  await edit()
  await edit()
  await page.getByRole("button", { name: "Create variable" }).click()
  await expect(name).toBeFocused()
  await expect(values).toHaveValue("")
  await expect(page.getByRole("tooltip")).toBeHidden()

  await page.keyboard.press("Shift+Tab")
  await expect(editor.getByRole("button", { name: "Close" })).toBeFocused()
  await expect(page.getByRole("tooltip")).toHaveText("Close")
})

test("Should align the delete footer with the dialog edges and focus Cancel", async ({ page }) => {
  await page.getByRole("button", { name: "Delete dirs" }).click()
  const dialog = page.getByRole("alertdialog", { name: "Delete variable" })
  await expect(dialog.getByRole("button", { name: "Cancel" })).toBeFocused()
  const insets = await dialog
    .getByRole("button", { name: "Delete" })
    .evaluate((button: HTMLButtonElement) => {
      const footer = button.parentElement
      const popup = button.closest("dialog")
      if (!footer || !popup) throw new Error("Missing dialog footer")
      return {
        dividerInset: popup.clientWidth - footer.offsetWidth,
        border: getComputedStyle(footer).borderTopWidth,
        right: popup.clientWidth - button.offsetLeft - button.offsetWidth,
        bottom: popup.clientHeight - button.offsetTop - button.offsetHeight,
      }
    })
  expect(insets).toEqual({ dividerInset: 0, border: "1px", right: 16, bottom: 12 })
})

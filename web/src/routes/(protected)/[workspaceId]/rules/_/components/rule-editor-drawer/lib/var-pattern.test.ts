import { describe, expect, it } from "vite-plus/test"

import { extractActiveVarQuery, tokenizePattern } from "./var-pattern.ts"

describe("tokenizePattern", () => {
  const builtins = new Set(["local_appdata", "program_files"])
  const userVars = new Set(["browser_dir"])

  it("Should classify built-ins, user vars, wildcards, and errors", () => {
    const tokens = tokenizePattern(
      "{{local_appdata}}\\{{browser_dir}}\\{{missing}}\\%APPDATA%\\*.exe",
      builtins,
      userVars,
    )
    expect(tokens).toEqual([
      { kind: "builtin", text: "{{local_appdata}}" },
      { kind: "text", text: "\\" },
      { kind: "user", text: "{{browser_dir}}" },
      { kind: "text", text: "\\" },
      { kind: "error", text: "{{missing}}" },
      { kind: "text", text: "\\" },
      { kind: "error", text: "%APPDATA%" },
      { kind: "text", text: "\\" },
      { kind: "wildcard", text: "*" },
      { kind: "text", text: ".exe" },
    ])
  })
})

describe("extractActiveVarQuery", () => {
  it("Should return active variable prefix inside unclosed braces", () => {
    expect(extractActiveVarQuery("{{loc", 5)).toEqual({ start: 0, query: "loc" })
    expect(extractActiveVarQuery("{{local_appdata}}\\", 18)).toBeNull()
  })
})

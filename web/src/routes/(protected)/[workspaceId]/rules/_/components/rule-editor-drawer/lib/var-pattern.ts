type PatternTokenKind = "text" | "builtin" | "user" | "wildcard" | "error"

interface PatternToken {
  kind: PatternTokenKind
  text: string
}

const TOKEN_REGEX = /(%[A-Za-z0-9_()]+%|\{\{[a-z][a-z0-9_]*\}\}|\{\{[^}]*\}\}|\{\{|\}\}|\*)/g

export const tokenizePattern = (
  value: string,
  builtinNames: ReadonlySet<string>,
  userNames: ReadonlySet<string>,
): PatternToken[] => {
  if (!value) return []
  const tokens: PatternToken[] = []
  let lastIndex = 0

  for (const match of value.matchAll(TOKEN_REGEX)) {
    const start = match.index ?? 0
    if (start > lastIndex) {
      tokens.push({ kind: "text", text: value.slice(lastIndex, start) })
    }
    const raw = match[0]
    if (raw === "*") {
      tokens.push({ kind: "wildcard", text: raw })
    } else if (raw.startsWith("{{") && raw.endsWith("}}") && raw.length > 4) {
      const name = raw.slice(2, -2)
      if (!/^[a-z][a-z0-9_]*$/.test(name)) {
        tokens.push({ kind: "error", text: raw })
      } else if (builtinNames.has(name)) {
        tokens.push({ kind: "builtin", text: raw })
      } else if (userNames.has(name)) {
        tokens.push({ kind: "user", text: raw })
      } else {
        tokens.push({ kind: "error", text: raw })
      }
    } else {
      tokens.push({ kind: "error", text: raw })
    }
    lastIndex = start + raw.length
  }

  if (lastIndex < value.length) {
    tokens.push({ kind: "text", text: value.slice(lastIndex) })
  }
  return tokens
}

export const extractActiveVarQuery = (
  value: string,
  cursor: number,
): { start: number; query: string } | null => {
  const before = value.slice(0, cursor)
  const openIdx = before.lastIndexOf("{{")
  if (openIdx === -1) return null
  const afterOpen = before.slice(openIdx + 2)
  if (afterOpen.includes("}}") || /\s/.test(afterOpen)) return null
  return { start: openIdx, query: afterOpen }
}

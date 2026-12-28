import type { RuleConditionDTO, RulePayloadDTO } from "#api"

export const createConditionDraft = (condition?: RuleConditionDTO) => ({
  pattern: condition?.path?.pattern ?? "",
  publisher: {
    publisher: condition?.publisher?.publisher ?? "",
    product: condition?.publisher?.product ?? "*",
    binary: condition?.publisher?.binary ?? "*",
    min_version: condition?.publisher?.min_version ?? "0.0.0.0",
    max_version: condition?.publisher?.max_version ?? "*",
  },
  hash: {
    algorithm: condition?.hash?.algorithm ?? "SHA256",
    hash: condition?.hash?.hash ?? "",
    file_name: condition?.hash?.file_name ?? "",
    file_length: String(condition?.hash?.file_length ?? 0),
  },
})

export type ConditionDraft = ReturnType<typeof createConditionDraft>

export const buildRuleCondition = (
  type: RulePayloadDTO["condition_type"],
  draft: ConditionDraft,
): RuleConditionDTO => {
  switch (type) {
    case "path":
      return { path: { pattern: draft.pattern } }
    case "publisher":
      return { publisher: { ...draft.publisher } }
    case "hash":
      return { hash: { ...draft.hash, file_length: Number(draft.hash.file_length) || 0 } }
  }
}

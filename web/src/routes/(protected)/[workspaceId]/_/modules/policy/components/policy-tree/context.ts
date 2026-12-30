import { createContext } from "svelte"

import type { PolicyAdapter } from "../../lib/policy.ts"

export interface PolicyTreeContext {
  readonly policy: PolicyAdapter
}

export const [getPolicyTreeContext, setPolicyTreeContext] = createContext<PolicyTreeContext>()

export const maskEmail = (email: string) => {
  const [local, domain] = email.split('@')
  if (!local || !domain) return email
  if (local.length <= 2) return `${local[0]}*@${domain}`

  return `${local[0]}${'*'.repeat(local.length - 2)}${local.at(-1)}@${domain}`
}

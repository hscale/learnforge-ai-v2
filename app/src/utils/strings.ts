/**
 * Convert a snake_case column name to a readable label.
 * Examples:
 *   "name_first_name" → "First Name"
 *   "emails_primary_email" → "Primary Email"
 *   "domain_name" → "Domain Name"
 *   "address_city" → "Address City"
 *   "id" → "ID"
 */
export function snakeToLabel(s: string): string {
  if (s === 'id') return 'ID'
  // Remove leading object prefix for common patterns like name_first_name → first_name
  let cleaned = s
  // If pattern is "prefix_rest" and rest still has underscores, strip prefix
  const parts = cleaned.split('_')
  if (parts.length > 2) {
    // e.g. name_first_name: drop "name" prefix
    // e.g. emails_primary_email: drop "emails" prefix
    // Heuristic: if first segment is a common prefix, strip it
    const prefix = parts[0]
    const knownPrefixes = ['name', 'emails', 'phones', 'links', 'address']
    if (knownPrefixes.includes(prefix)) {
      cleaned = parts.slice(1).join('_')
    }
  }
  return cleaned
    .split('_')
    .map(w => w.charAt(0).toUpperCase() + w.slice(1))
    .join(' ')
}

/**
 * Naive plural → singular conversion for common CRM entities.
 * Falls back to stripping trailing 's'.
 */
/**
 * Convert camelCase to snake_case.
 * "companyId" → "company_id"
 */
export function camelToSnake(s: string): string {
  return s.replace(/[A-Z]/g, c => '_' + c.toLowerCase())
}

/**
 * Capitalize the first letter.
 */
export function capitalize(s: string): string {
  return s.charAt(0).toUpperCase() + s.slice(1)
}

export function pluralToSingular(plural: string): string {
  const map: Record<string, string> = {
    people: 'person',
    companies: 'company',
    opportunities: 'opportunity',
    activities: 'activity',
    categories: 'category',
  }
  if (map[plural]) return map[plural]
  if (plural.endsWith('ies')) return plural.slice(0, -3) + 'y'
  if (plural.endsWith('ses')) return plural.slice(0, -2)
  if (plural.endsWith('s')) return plural.slice(0, -1)
  return plural
}

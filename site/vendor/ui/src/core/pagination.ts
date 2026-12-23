export type PaginationEntry = number | 'start-gap' | 'end-gap'

export function pageCount(pages: number): number {
  return Number.isFinite(pages)
    ? Math.min(Number.MAX_SAFE_INTEGER, Math.max(0, Math.floor(pages)))
    : 0
}

export function currentPage(page: number, pages: number): number {
  return Math.min(
    Math.max(1, pageCount(pages)),
    Math.max(1, Number.isFinite(page) ? Math.floor(page) : 1),
  )
}

function range(start: number, end: number): number[] {
  if (end < start) return []
  const entries: number[] = []
  for (let value = start; value <= end; value++) entries.push(value)
  return entries
}

/**
 * The visible pages. The first and last page stay, with `siblings` on each side of the current
 * page. Near either end the gap becomes real pages, so a long list keeps one slot count and the
 * row does not grow or shrink as the page changes. Only the requested window is built.
 */
export function paginationEntries(page: number, pages: number, siblings = 1): PaginationEntry[] {
  const count = pageCount(pages)
  if (!count) return []
  const current = currentPage(page, count)
  const radius = Math.min(pageCount(siblings), count)
  const boundary = 1
  // Two ends, two gaps, and the current page with its siblings.
  if (count <= 2 * boundary + 2 * radius + 3) return range(1, count)

  const siblingsStart = Math.max(
    Math.min(current - radius, count - boundary - radius * 2 - 1),
    boundary + 2,
  )
  const siblingsEnd = Math.min(
    Math.max(current + radius, boundary + radius * 2 + 2),
    count - boundary - 1,
  )

  const entries: PaginationEntry[] = range(1, Math.min(boundary, count))
  if (siblingsStart > boundary + 2) entries.push('start-gap')
  else if (boundary + 1 < count - boundary) entries.push(boundary + 1)
  if (siblingsEnd >= siblingsStart) entries.push(...range(siblingsStart, siblingsEnd))
  if (siblingsEnd < count - boundary - 1) entries.push('end-gap')
  else if (count - boundary > boundary) entries.push(count - boundary)
  entries.push(...range(Math.max(count - boundary + 1, boundary + 1), count))
  return entries
}

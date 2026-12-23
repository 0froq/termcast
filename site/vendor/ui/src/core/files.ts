/** A short uppercase badge for a file name, drawn from its extension. */
export function fileKind(name: string): string {
  const extension = name.slice(name.lastIndexOf('.') + 1).toLowerCase()
  const kind: Record<string, string> = {
    avif: 'IMG',
    bmp: 'IMG',
    csv: 'SHEET',
    css: 'CODE',
    doc: 'DOC',
    docx: 'DOC',
    gif: 'IMG',
    heic: 'IMG',
    html: 'CODE',
    jpeg: 'IMG',
    jpg: 'IMG',
    js: 'CODE',
    json: 'DATA',
    key: 'SLIDE',
    md: 'TEXT',
    mov: 'VIDEO',
    mp3: 'AUDIO',
    mp4: 'VIDEO',
    odp: 'SLIDE',
    odt: 'DOC',
    pdf: 'PDF',
    png: 'IMG',
    ppt: 'SLIDE',
    pptx: 'SLIDE',
    rar: 'ZIP',
    rtf: 'DOC',
    svg: 'IMG',
    tar: 'ZIP',
    tsv: 'SHEET',
    ts: 'CODE',
    txt: 'TEXT',
    wav: 'AUDIO',
    webm: 'VIDEO',
    webp: 'IMG',
    xls: 'SHEET',
    xlsx: 'SHEET',
    xml: 'DATA',
    yml: 'DATA',
    yaml: 'DATA',
    zip: 'ZIP',
  }
  if (kind[extension]) return kind[extension]
  if (extension.length > 0 && extension.length <= 4) return extension.toUpperCase()
  return 'FILE'
}

/** A file size in the unit a person reads it in. */
export function fileSize(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes <= 0) return '0 KB'
  const units = ['B', 'KB', 'MB', 'GB']
  const power = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1)
  const value = bytes / 1024 ** power
  const digits = power === 0 || value >= 10 ? 0 : 1
  return `${value.toFixed(digits)} ${units[power]}`
}

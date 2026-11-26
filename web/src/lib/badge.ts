// Badge() returns a Markdown image with an inline SVG; pull out the parts.
export function parseBadge(md: string): { alt: string; src: string } | null {
  const m = /!\[([^\]]*)\]\((data:image\/svg\+xml;base64,[A-Za-z0-9+/=]+)\)/.exec(md)
  return m ? { alt: m[1], src: m[2] } : null
}

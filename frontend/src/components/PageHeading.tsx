import type { ReactNode } from 'react'

// PageHeading is the title row every page starts with: a large title, an
// optional line of context and optional actions on the right.
export function PageHeading({ title, subtitle, action }: { title: string; subtitle?: string; action?: ReactNode }) {
  return <div className="page-heading"><div><h1>{title}</h1>{subtitle && <p>{subtitle}</p>}</div>{action && <div className="heading-actions">{action}</div>}</div>
}

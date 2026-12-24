// BrandLogo is Música Nativa's mark: three sound bars on the accent color.
export function BrandLogo() {
  return <svg className="brand-logo" viewBox="0 0 32 32" aria-hidden="true">
    <defs>
      <linearGradient id="brand-logo-fill" x1="0" y1="0" x2="1" y2="1">
        <stop offset="0" style={{ stopColor: 'var(--accent)' }} />
        <stop offset="1" style={{ stopColor: 'var(--accent)', stopOpacity: 0.62 }} />
      </linearGradient>
    </defs>
    <rect width="32" height="32" rx="9" fill="url(#brand-logo-fill)" />
    <circle cx="16" cy="16" r="10.5" fill="none" stroke="var(--on-accent)" strokeOpacity=".22" strokeWidth="1.4" />
    <rect x="9.6" y="13" width="3.2" height="8" rx="1.6" fill="var(--on-accent)" />
    <rect x="14.4" y="8.5" width="3.2" height="15" rx="1.6" fill="var(--on-accent)" />
    <rect x="19.2" y="11" width="3.2" height="11" rx="1.6" fill="var(--on-accent)" />
  </svg>
}

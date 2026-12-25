import { useEffect, useState } from 'react'
import { Events } from '@wailsio/runtime'
import type { ScanProgress } from '../../bindings/musica-nativa/internal/core/models'

// ScanStatus shows scan progress. It listens on its own, so progress messages
// re-render this line only.
export function ScanStatus({ onViewLibrary }: { onViewLibrary: () => void }) {
  const [scan, setScan] = useState<ScanProgress | null>(null)
  useEffect(() => Events.On('library:scan-progress', (event) => setScan(event.data as ScanProgress)), [])
  if (scan?.phase !== 'scanning') return null
  return <div className="scan-status" role="status"><span className="scan-spinner" aria-hidden="true" />{scan.message || 'Buscando música…'}<button onClick={onViewLibrary}>Ver biblioteca</button></div>
}

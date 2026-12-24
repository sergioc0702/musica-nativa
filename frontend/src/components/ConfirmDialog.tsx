import { useRef, useState } from 'react'
import { TriangleAlert } from 'lucide-react'
import { Dialog } from './Dialog'

type ConfirmDialogProps = {
  open: boolean
  title: string
  description: string
  confirmLabel: string
  onConfirm: () => Promise<void> | void
  onClose: () => void
}

// ConfirmDialog asks before a destructive action. The focus starts on
// "Cancelar" so pressing Enter by accident does not delete anything.
export function ConfirmDialog({ open, title, description, confirmLabel, onConfirm, onClose }: ConfirmDialogProps) {
  const [busy, setBusy] = useState(false)
  const cancelButton = useRef<HTMLButtonElement>(null)

  const confirm = async () => {
    if (busy) return
    setBusy(true)
    try {
      await onConfirm()
      onClose()
    } finally {
      setBusy(false)
    }
  }

  return <Dialog open={open} onClose={busy ? () => {} : onClose} title={title} icon={<TriangleAlert size={19} />} className="confirm-dialog" initialFocusRef={cancelButton}>
    <p>{description}</p>
    <div className="dialog-actions">
      <button ref={cancelButton} type="button" className="secondary-button" onClick={onClose} disabled={busy}>Cancelar</button>
      <button type="button" className="primary-button danger" onClick={() => void confirm()} disabled={busy}>{busy ? 'Eliminando…' : confirmLabel}</button>
    </div>
  </Dialog>
}

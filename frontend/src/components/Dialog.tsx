import { useEffect, useId, useRef, type ReactNode, type RefObject } from 'react'
import { X } from 'lucide-react'

type DialogProps = {
  open: boolean
  onClose: () => void
  title: string
  icon?: ReactNode
  className?: string
  initialFocusRef?: RefObject<HTMLElement>
  children: ReactNode
}

// Dialog is the app's modal window on top of the native <dialog> element.
// showModal() puts it in the top layer, makes the rest of the app inert and
// handles focus containment and Escape; closing restores the focus to the
// button that opened it. Only the title row lives here, so each dialog can
// keep its own content and form.
export function Dialog({ open, onClose, title, icon, className = '', initialFocusRef, children }: DialogProps) {
  const dialogRef = useRef<HTMLDialogElement>(null)
  const titleId = useId()

  useEffect(() => {
    const node = dialogRef.current
    if (!node) return
    if (open) {
      if (!node.open) node.showModal()
      const focusTarget = initialFocusRef?.current ?? node.querySelector<HTMLElement>('[data-autofocus]')
      focusTarget?.focus()
    } else if (node.open) {
      node.close()
    }
  }, [open, initialFocusRef])

  // If the dialog is removed from the page while open, close it first so the
  // browser can give the focus back to the element that opened it.
  useEffect(() => () => {
    const node = dialogRef.current
    if (node?.open) node.close()
  }, [])

  return <dialog ref={dialogRef} className="dialog-native" aria-labelledby={titleId}
    onCancel={(event) => { event.preventDefault(); onClose() }}
    onMouseDown={(event) => { if (event.target === event.currentTarget) onClose() }}>
    {open && <div className={`dialog-card ${className}`.trim()}>
      <div className="dialog-title-row">
        {icon && <span className="dialog-icon">{icon}</span>}
        <button type="button" className="icon-button dialog-close" onClick={onClose} aria-label="Cerrar"><X size={17} /></button>
      </div>
      <h2 id={titleId}>{title}</h2>
      {children}
    </div>}
  </dialog>
}

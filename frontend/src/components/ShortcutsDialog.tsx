import { Keyboard } from 'lucide-react'
import { Dialog } from './Dialog'
import { ShortcutList } from './ShortcutList'

// ShortcutsDialog shows every shortcut from anywhere in the app with the ?
// key (or the keyboard button in the top bar).
export function ShortcutsDialog({ open, onClose }: { open: boolean; onClose: () => void }) {
  return <Dialog open={open} onClose={onClose} title="Atajos de teclado" icon={<Keyboard size={19} />} className="shortcuts-dialog">
    <p>Funcionan en toda la app mientras no estés escribiendo ni tengas un diálogo abierto.</p>
    <ShortcutList />
  </Dialog>
}

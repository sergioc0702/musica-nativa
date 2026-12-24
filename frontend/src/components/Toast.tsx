import { AnimatePresence, motion } from 'motion/react'
import { X } from 'lucide-react'

// Toast is the short message at the bottom right ("Playlist creada.",
// "Tema guardado."…). It is a status region so screen readers read it too.
export function Toast({ message, reducedMotion, onDismiss }: { message: string; reducedMotion: boolean; onDismiss: () => void }) {
  return <AnimatePresence>
    {message && <motion.div className="toast" role="status" initial={reducedMotion ? false : { opacity: 0, y: 8 }} animate={{ opacity: 1, y: 0 }} exit={{ opacity: 0, y: 5 }} transition={{ duration: reducedMotion ? 0 : 0.16 }}>
      <span className="toast-dot" />{message}<button type="button" onClick={onDismiss} aria-label="Cerrar aviso"><X size={15} /></button>
    </motion.div>}
  </AnimatePresence>
}

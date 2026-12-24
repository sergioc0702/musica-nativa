// Every keyboard shortcut the app listens for, with the keys to show and what
// they do. The settings page and the ? dialog both read this list.
export type ShortcutEntry = [keys: string[], action: string]

export const shortcutList: ShortcutEntry[] = [
  [['Espacio'], 'Reproducir o pausar'],
  [['Ctrl', '→'], 'Siguiente canción'],
  [['Ctrl', '←'], 'Canción anterior'],
  [['→'], 'Adelantar 5 segundos'],
  [['←'], 'Retroceder 5 segundos'],
  [['Ctrl', '↑'], 'Subir el volumen'],
  [['Ctrl', '↓'], 'Bajar el volumen'],
  [['S'], 'Aleatorio'],
  [['R'], 'Repetir: no, toda la cola o esta canción'],
  [['E'], 'Abrir o cerrar el ecualizador'],
  [['L'], 'Mostrar u ocultar la letra'],
  [['C'], 'Mostrar u ocultar la cola'],
  [['Ctrl', 'K'], 'Buscar'],
  [['?'], 'Mostrar los atajos de teclado'],
  [['Esc'], 'Cerrar el panel o diálogo abierto'],
]

import type { Theme } from '../../bindings/musica-nativa/internal/core/models'

// The built-in Nocturno theme, also used while the saved themes load.
export const defaultTheme: Theme = {
  id: 'nocturno', name: 'Nocturno', background: '#121214', accent: '#ff7a59',
  surface: '#1d1d21', text: '#f4f4f6', muted: '#a1a1aa', builtIn: true,
}

// newThemeDraft is a fresh custom theme: no id yet, so saving creates a new
// one instead of overwriting the theme that was edited before.
export function newThemeDraft(): Theme {
  return { ...defaultTheme, id: '', name: 'Mi tema', builtIn: false, backgroundImage: '' }
}

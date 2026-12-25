import { useCallback, useState, type Dispatch, type SetStateAction } from 'react'
import { LibraryService } from '../../bindings/musica-nativa/internal/core'
import type { AppState, Theme } from '../../bindings/musica-nativa/internal/core/models'
import { displayError } from '../lib/errors'
import { newThemeDraft } from '../lib/theme'

type ThemeEditorDeps = {
  setState: Dispatch<SetStateAction<AppState>>
  notify: (message: string) => void
}

// useThemeEditor owns the theme editor's draft. "Crear un tema" resets it to
// a fresh draft so saving never overwrites the theme edited before, and
// "Editar" loads a saved custom theme into the same editor.
export function useThemeEditor({ setState, notify }: ThemeEditorDeps) {
  const [editor, setEditor] = useState<Theme>(newThemeDraft)
  const [imagePreview, setImagePreview] = useState('')
  const [editorOpen, setEditorOpen] = useState(false)

  const newTheme = useCallback(() => {
    setEditor(newThemeDraft())
    setImagePreview('')
    setEditorOpen(true)
  }, [])

  const editTheme = useCallback((theme: Theme) => {
    setEditor({ ...theme })
    setImagePreview('')
    setEditorOpen(true)
  }, [])

  const closeEditor = useCallback(() => setEditorOpen(false), [])
  const clearBackground = useCallback(() => setImagePreview(''), [])

  const selectTheme = useCallback(async (themeID: string) => {
    try {
      await LibraryService.ApplyTheme(themeID)
      setState((current) => ({ ...current, activeTheme: themeID }))
      notify('Tema aplicado a toda la aplicación.')
    } catch (error) { notify(displayError(error)) }
  }, [notify, setState])

  const saveTheme = useCallback(async () => {
    const nextTheme = { ...editor, backgroundImage: imagePreview || editor.backgroundImage || '' }
    try {
      const result = await LibraryService.SaveTheme(nextTheme)
      setState((current) => ({ ...current, themes: result.themes }))
      // Keep the saved id so the next save updates this theme instead of
      // creating a copy.
      setEditor(result.theme)
      setEditorOpen(true)
      setImagePreview('')
      notify('Tema guardado. Elige “Usar” para aplicarlo.')
    } catch (error) { notify(displayError(error)) }
  }, [editor, imagePreview, notify, setState])

  const deleteTheme = useCallback(async (themeID: string) => {
    try {
      const result = await LibraryService.DeleteTheme(themeID)
      setState((current) => ({ ...current, themes: result.themes, activeTheme: result.activeTheme }))
      if (editor.id === themeID) {
        setEditor(newThemeDraft())
        setImagePreview('')
        setEditorOpen(false)
      }
      notify('Tema eliminado.')
    } catch (error) { notify(displayError(error)) }
  }, [editor.id, notify, setState])

  const readBackground = useCallback((file?: File) => {
    if (!file) return
    if (file.size > 8 * 1024 * 1024) {
      notify('La imagen debe pesar menos de 8 MB.')
      return
    }
    const reader = new FileReader()
    reader.onload = () => setImagePreview(String(reader.result || ''))
    reader.readAsDataURL(file)
  }, [notify])

  return { editor, setEditor, imagePreview, editorOpen, newTheme, editTheme, closeEditor, clearBackground, selectTheme, saveTheme, deleteTheme, readBackground }
}

// displayError turns whatever a Wails call rejected with into a line of text
// that can be shown in a toast or under a field.
export function displayError(error: unknown) {
  return error instanceof Error ? error.message : String(error || 'Ocurrió un problema.')
}

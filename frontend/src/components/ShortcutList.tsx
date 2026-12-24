import { shortcutList } from '../lib/shortcuts'

// ShortcutList is shared by the keyboard shortcuts dialog and the settings
// page, so both always show the same keys.
export function ShortcutList() {
  return <dl className="shortcut-list">
    {shortcutList.map(([keys, action]) => <div key={action}>
      <dt>{keys.map((key) => <kbd key={key}>{key}</kbd>)}</dt>
      <dd>{action}</dd>
    </div>)}
  </dl>
}

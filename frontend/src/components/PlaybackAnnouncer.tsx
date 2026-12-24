import type { Track } from '../../bindings/musica-nativa/internal/library/models'

// PlaybackAnnouncer tells screen reader users which song started or paused.
// The message only changes with the song or the play state, never with the
// position, so it does not repeat four times a second while listening.
export function PlaybackAnnouncer({ track, isPlaying }: { track?: Track; isPlaying: boolean }) {
  const message = track
    ? `${isPlaying ? 'Reproduciendo' : 'En pausa'}: ${track.title}${track.artist ? `, de ${track.artist}` : ''}`
    : ''
  return <div className="sr-only" role="status" aria-live="polite" aria-atomic="true">{message}</div>
}

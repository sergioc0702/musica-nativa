package backend

import (
	"os"
	"path/filepath"

	"musica-nativa/internal/backend/audio"
	"musica-nativa/internal/backend/storage"
	"musica-nativa/internal/contract"
)

var _ contract.Session = (*LibraryService)(nil)

// OpenProfile locates the Windows profile and constructs an owned session.
// Import is opt-in, and never replaces an existing catalog.
func OpenProfile(importPrevious bool) (contract.Session, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	profile := filepath.Join(dir, "MusicaNativaGio", "library.db")
	if importPrevious {
		if err := storage.CopyProfile(filepath.Join(dir, "MusicaNativa", "library.db"), profile); err != nil {
			return nil, err
		}
	}
	db, err := storage.OpenStore(profile)
	if err != nil {
		return nil, err
	}
	return NewLibraryService(db, audio.NewAudioPlayer()), nil
}

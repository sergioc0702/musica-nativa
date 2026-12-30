package main

import (
	"fmt"
	"os"
	"slices"

	"musica-nativa/internal/backend"
	"musica-nativa/internal/backend/updater"
	"musica-nativa/internal/contract"
	"musica-nativa/internal/frontend"
)

// main is the only place where the two implementations are wired together.
func main() {
	args := os.Args[1:]
	if len(args) == 1 && args[0] == "--icon-license" {
		fmt.Print(frontend.IconLicense())
		return
	}
	if updater.RunHelper(args) {
		return
	}
	lock, err := updater.LockProfile()
	if err != nil {
		updater.ProfileLockedMessage(err)
		return
	}
	defer updater.UnlockProfile(lock)
	importPrevious := slices.Contains(args, "--import-stable")
	open := func() (contract.Session, error) { return backend.OpenProfile(importPrevious) }
	frontend.Run(open, updater.Client{Args: args})
}

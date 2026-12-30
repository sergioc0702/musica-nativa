//go:build windows

package settings

import (
	"context"
	"time"

	"gioui.org/io/system"

	"musica-nativa/internal/frontend/ui"
)

func CheckUpdates(u *ui.State) {
	u.UpdateConfirmVersion = ""
	if !u.UpdateState.BeginCheck() {
		return
	}
	go RunUpdateCheck(u)
}

func RunUpdateCheck(u *ui.State) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	o, e := u.Updates.Check(ctx)
	u.UpdateState.FinishCheck(o, e, time.Now())
	u.Invalidate()
}

func applyNativeUpdate(u *ui.State, version string) {
	o, ok := u.UpdateState.BeginApply(version)
	if !ok {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		e := u.Updates.Stage(ctx, o)
		u.UpdateState.FinishApply(e)
		u.Invalidate()
		if e == nil {
			u.Perform(system.ActionClose)
		}
	}()
}

//go:build !wails && !windows

package gioapp

import "gioui.org/app"

func (c *nativeWindowChrome) view(e app.ViewEvent, theme Theme) {}
func (c *nativeWindowChrome) sync(theme Theme)                  {}
func nativeSystemReducedMotion() bool                           { return false }

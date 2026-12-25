//go:build gio && !windows

package main

import "gioui.org/app"

func (c *nativeWindowChrome) view(e app.ViewEvent, theme Theme) {}
func (c *nativeWindowChrome) sync(theme Theme)                  {}

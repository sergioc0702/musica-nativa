package commands

import (
	"runtime"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"

	"musica-nativa/internal/frontend/ui"
)

func ChooseFolder(u *ui.State) {
	u.Send(func(s ui.Service) error {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		if err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED); err != nil {
			return err
		}
		defer ole.CoUninitialize()
		shell, e := oleutil.CreateObject("Shell.Application")
		if e != nil {
			return e
		}
		defer shell.Release()
		d, e := shell.QueryInterface(ole.IID_IDispatch)
		if e != nil {
			return e
		}
		defer d.Release()
		folder, e := oleutil.CallMethod(d, "BrowseForFolder", 0, "Añadir música", 65)
		if e != nil {
			return e
		}
		defer folder.Clear()
		if folder.ToIDispatch() == nil {
			return nil
		}
		item, e := oleutil.GetProperty(folder.ToIDispatch(), "Self")
		if e != nil {
			return e
		}
		defer item.Clear()
		path, e := oleutil.GetProperty(item.ToIDispatch(), "Path")
		if e != nil {
			return e
		}
		defer path.Clear()
		_, e = s.AddFolders([]string{path.ToString()})
		return e
	})
}

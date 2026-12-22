// SPDX-License-Identifier: ISC

package dialog

import (
	"errors"

	"github.com/ebitengine/purego/objc"
)

func choose(title, suggested string, folder bool) (path string, err error) {
	sel := objc.RegisterName
	queue := objc.ID(objc.GetClass("NSOperationQueue")).Send(sel("mainQueue"))
	if queue == 0 {
		return "", errors.New("cannot access the main queue")
	}
	done := make(chan struct{})
	show := objc.NewBlock(func(_ objc.Block) {
		app := objc.ID(objc.GetClass("NSApplication")).Send(sel("sharedApplication"))
		window := app.Send(sel("mainWindow"))
		var panel objc.ID
		if suggested != "" {
			panel = objc.ID(objc.GetClass("NSSavePanel")).Send(sel("savePanel"))
		} else {
			panel = objc.ID(objc.GetClass("NSOpenPanel")).Send(sel("openPanel"))
		}
		if window == 0 || panel == 0 {
			err = errors.New("cannot open the file panel")
			close(done)
			return
		}
		nsString := func(s string) objc.ID {
			return objc.ID(objc.GetClass("NSString")).Send(sel("stringWithUTF8String:"), s)
		}
		panel.Send(sel("setMessage:"), nsString(title))
		if suggested != "" {
			panel.Send(sel("setNameFieldStringValue:"), nsString(suggested))
		} else if folder {
			panel.Send(sel("setCanChooseDirectories:"), true)
			panel.Send(sel("setCanChooseFiles:"), false)
		}
		// A sheet lets the main thread continue servicing the editor's event loop.
		complete := objc.NewBlock(func(_ objc.Block, response int64) {
			if response != 1 { // NSModalResponseOK
				err = ErrCancelled
			} else if p := panel.Send(sel("URL")).Send(sel("path")); p != 0 {
				path = objc.Send[string](p, sel("UTF8String"))
			}
			close(done)
		})
		defer complete.Release()
		panel.Send(sel("beginSheetModalForWindow:completionHandler:"), window, complete)
	})
	defer show.Release()
	queue.Send(sel("addOperationWithBlock:"), show)
	<-done
	return path, err
}

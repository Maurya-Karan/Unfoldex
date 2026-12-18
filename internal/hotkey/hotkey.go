// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Karan Maurya

package hotkey

import (
	"context"
	"dirread/internal/config"
	"dirread/internal/handlers"
	"dirread/internal/handlers/builds"
	"dirread/internal/view"

	//	"log"
	"sync/atomic"

	"gioui.org/app"
	"gioui.org/unit"
	"github.com/gen2brain/beeep"
	"golang.design/x/hotkey"
)

func ListenKey(ctx context.Context, pf *config.Platform) error {

	mods, key := builds.GetKeys(pf.Hotkey)
	hk := hotkey.New(mods, key)
	err := hk.Register()
	if err != nil {
		return err
	}
	defer hk.Unregister()
	//	log.Printf("Hotkey: %v (%s) is registered\n", hk, pf.Hotkey)

	var isOpen atomic.Bool

	th := view.NewTheme()

	for {
		select {
		case <-ctx.Done():
			return nil
		case _, ok := <-hk.Keydown():
			if !ok {
				return nil
			}
		}

		paths, exp, err := builds.SelectedFolders()
		if err != nil {
			//	log.Printf("Error Fetching Folders: %v\n", err)
			beeep.Alert("Error Getting the Folders", err.Error(), "")
		} else if exp && isOpen.CompareAndSwap(false, true) {
			go func(selected []string) {
				defer isOpen.Store(false)
				w := new(app.Window)
				w.Option(app.Decorated(false))
				w.Option(app.Title("Unfoldex"))
				w.Option(app.MaxSize(unit.Dp(1440), unit.Dp(720)))
				w.Option(app.MinSize(unit.Dp(300), unit.Dp(100)))
				if err := handlers.Overlay(w, th, selected); err != nil {
					//	log.Printf("Overlay error: %v\n", err)
					beeep.Alert("Overlay Error", err.Error(), "")
				}
			}(paths)
		}

		select {
		case <-ctx.Done():
			return nil
		case <-hk.Keyup():
		}

	}
}

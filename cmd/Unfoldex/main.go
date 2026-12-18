// Unfoldex - A lightweight cross-platform multi-folder Quick Look preview utility.
// Copyright (C) 2026 Karan Maurya
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, version 3 of the License.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.
//
// Contact: https://mauryakaran.com

package main

import (
	"context"

	//	"log"
	"os"
	"os/signal"
	"syscall"

	"gioui.org/app"

	"dirread/internal/config"
	"dirread/internal/hotkey"

	"github.com/gen2brain/beeep"
)

func main() {
	pf := config.MustLoad()
	beeep.AppName = "Unfoldex"
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		err := hotkey.ListenKey(ctx, pf)
		if err != nil {
			beeep.Alert("Hotkey Registration Failed", err.Error(), "appicon.png")
			//	log.Fatalf("hotkey listener failed: %v", err)
		}
		os.Exit(0)
	}()
	beeep.Notify(pf.Hotkey, "Hotkey Registered.\nYou can customize the hotkey in config.json file.", "appicon.png")
	app.Main()
}

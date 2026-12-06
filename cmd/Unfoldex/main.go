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
	beeep.Notify("Hotkey Registered", "You can customize the hotkey in config.json following below path. \n C:\\Users\\<YOUR_USERNAME>\\AppData\\Roaming\\Unfoldex\\config.json", "appicon.png")
	app.Main()
}

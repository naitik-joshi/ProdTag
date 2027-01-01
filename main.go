package main

import (
	"ProdTag/internal/bundle"
	"ProdTag/internal/core"
	"ProdTag/internal/runtimefiles"
	"embed"
	"fmt"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var icon []byte

func main() {
	core.Version = bundle.Version()
	runtimefiles.Source = bundle.Files()
	app := NewApp()

	err := wails.Run(&options.App{
		Title:       "ProdTag",
		Width:       1080,
		Height:      740,
		MinWidth:    820,
		MinHeight:   560,
		AssetServer: &assetserver.Options{Assets: assets},
		DragAndDrop: &options.DragAndDrop{EnableFileDrop: true, DisableWebViewDrop: true},
		// Shown once the page is ready, so there is no blank flash.
		StartHidden:      true,
		BackgroundColour: &options.RGBA{R: 247, G: 245, B: 242, A: 255},
		OnStartup:        app.startup,
		OnDomReady:       wailsruntime.WindowShow,
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "com.prodtag.desktop",
			OnSecondInstanceLaunch: func(options.SecondInstanceData) {
				wailsruntime.WindowUnminimise(app.ctx)
				wailsruntime.Show(app.ctx)
			},
		},
		Mac: &mac.Options{
			TitleBar: mac.TitleBarHiddenInset(),
			About:    &mac.AboutInfo{Title: "ProdTag " + core.Version, Message: "Plays your producer tag when a command finishes.", Icon: icon},
		},
		Windows: &windows.Options{Theme: windows.SystemDefault},
		Linux:   &linux.Options{Icon: icon, ProgramName: "ProdTag"},
		Bind:    []interface{}{app},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "ProdTag:", err)
		os.Exit(1)
	}
}

package main

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"

	"github.com/Tangerg/flame/packages/local-runtime/webassets"

	"github.com/egoist/mygo"
)

//go:embed all:assets/web
var assets embed.FS

const (
	defaultWindowWidth  = 1440
	defaultWindowHeight = 900
	minimumWindowWidth  = 1120
	minimumWindowHeight = 720
)

// registerDesktopWeb serves the staged Web product at mygo://localhost/ in
// builds. Development builds load the Vite server through MYGO_DEV_URL instead.
func registerDesktopWeb() error {
	if mygo.IsDev() {
		return nil
	}
	handler, err := desktopWebHandler()
	if err != nil {
		return err
	}
	if err := mygo.Protocol.Handle("mygo", handler); err != nil {
		return fmt.Errorf("register desktop web assets: %w", err)
	}
	return nil
}

func desktopWebHandler() (http.Handler, error) {
	distribution, err := fs.Sub(assets, "assets/web")
	if err != nil {
		return nil, err
	}
	handler, err := webassets.New(distribution.Open)
	if err != nil {
		return nil, err
	}
	return handler, nil
}

func desktopWindowOptions() mygo.WindowOptions {
	return mygo.WindowOptions{
		Title:           productName,
		Width:           defaultWindowWidth,
		Height:          defaultWindowHeight,
		MinWidth:        minimumWindowWidth,
		MinHeight:       minimumWindowHeight,
		URL:             "/",
		BackgroundColor: desktopWindowBackground(),
		// The app draws the title bar under the system window controls, as the
		// compact toolbar of the former native host did.
		TitleBarStyle: mygo.TitleBarHiddenInset,
	}
}

func desktopWindowBackground() string {
	if systemPrefersDarkAppearance() {
		return fmt.Sprintf("#%02x%02x%02x", bootstrapDarkRed, bootstrapDarkGreen, bootstrapDarkBlue)
	}
	return fmt.Sprintf("#%02x%02x%02x", bootstrapLightRed, bootstrapLightGreen, bootstrapLightBlue)
}

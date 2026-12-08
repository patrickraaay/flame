package main

import (
	"errors"
	"log"

	"github.com/Tangerg/flame/apps/desktop/internal/bridge"

	"github.com/egoist/mygo"
)

var (
	notificationOpenedEvent = mygo.NewEvent[bridge.NotificationTarget](bridge.NotificationOpenedEvent)
	viewLinkAvailableEvent  = mygo.NewEvent[bridge.ViewLink](bridge.ViewLinkAvailableEvent)
)

func main() {
	host, err := defaultDesktopHost()
	if err != nil {
		log.Fatal(err)
	}
	if err := registerDesktopWeb(); err != nil {
		log.Fatal(err)
	}
	mygo.Bind(host)
	mygo.App.OnOpenURL(func(value string) {
		link := host.captureViewLink(value)
		if link == nil {
			return
		}
		// Before the window exists the link waits for TakeViewLink.
		if !host.reveal() {
			return
		}
		if err := viewLinkAvailableEvent.Emit(host.window(), *link); err != nil {
			log.Printf("desktop host: announce view link: %v", err)
		}
	})
	mygo.App.WhenReady(func() {
		window := mygo.NewWindow(desktopWindowOptions())
		shell := nativeShell{
			window: window,
			reveal: func() {
				window.Restore()
				window.Show()
				window.Focus()
			},
			directories: mygoWorkingDirectoryPicker{window: window},
			exports:     mygoExportPicker{window: window},
			notifications: mygoNotifications{
				window:  window,
				targets: host.notificationTargets,
			},
		}
		if err := host.bind(shell); err != nil {
			log.Fatal(err)
		}
		host.startNotifications()
		mygo.App.OnNotificationClick(host.notificationClicked)
		discardExport := func() {
			if err := host.transfer.abort(); err != nil {
				log.Printf("desktop host: discard export: %v", err)
			}
		}
		window.OnClose(func(*mygo.CloseEvent) { discardExport() })
		window.Page().OnDidNavigate(func(string) { discardExport() })
	})
	err = errors.Join(mygo.App.Run(), host.transfer.abort())
	if err != nil {
		log.Fatal(err)
	}
}

package main

import (
	"errors"
	"fmt"
	"log"

	"github.com/Tangerg/flame/apps/desktop/internal/bridge"

	"github.com/egoist/mygo"
)

type systemNotifications interface {
	authorization() (bridge.NotificationAuthorization, error)
	requestAuthorization() error
	send(notification bridge.DesktopNotification) error
}

// Only DesktopHost may expose IPC; the notification runtime stays behind it.
type mygoNotifications struct {
	window  *mygo.Window
	targets *notificationTargets
}

func (n mygoNotifications) send(notification bridge.DesktopNotification) error {
	var stored bool
	if notification.Target != "" {
		if err := n.targets.put(notification.ID, string(notification.Target)); err != nil {
			return fmt.Errorf("remember notification target: %w", err)
		}
		stored = true
	}
	options := mygo.NotificationOptions{
		ID:    notification.ID,
		Title: notification.Title,
		Body:  notification.Body,
	}
	if err := mygo.NewNotification(options).Show(); err != nil {
		if !stored {
			return err
		}
		return errors.Join(err, n.targets.remove(notification.ID))
	}
	return nil
}

// startNotifications records whether the packaged app can show notifications.
// An unbundled build has no notification centre; that absence must not prevent
// the rest of the Desktop from starting.
func (d *DesktopHost) startNotifications() {
	if d.shell == nil || !mygo.NotificationsSupported() {
		return
	}
	d.notificationsReady.Store(true)
}

func (d *DesktopHost) notificationClicked(id string) {
	if d.shell == nil {
		return
	}
	target, err := d.notificationTargets.take(id)
	if err != nil {
		log.Printf("desktop host: read notification target: %v", err)
		return
	}
	admitted, err := bridge.NewNotificationTarget(target)
	if err != nil {
		return
	}
	if err := notificationOpenedEvent.Emit(d.shell.window, admitted); err != nil {
		log.Printf("desktop host: announce notification target: %v", err)
	}
}

func (d *DesktopHost) NotificationAuthorization() (bridge.NotificationAuthorization, error) {
	if !d.notificationsReady.Load() {
		return bridge.NotificationsUnsupported, nil
	}
	status, err := d.shell.notifications.authorization()
	if err != nil {
		return "", fmt.Errorf("desktop host: check notification authorization: %w", err)
	}
	return status, nil
}

func (d *DesktopHost) RequestNotificationAuthorization() (bridge.NotificationAuthorization, error) {
	status, err := d.NotificationAuthorization()
	if err != nil || status != bridge.NotificationsUndecided {
		return status, err
	}
	if err := d.shell.notifications.requestAuthorization(); err != nil {
		return "", fmt.Errorf("desktop host: request notification authorization: %w", err)
	}
	return d.NotificationAuthorization()
}

func (d *DesktopHost) SendNotification(notification bridge.DesktopNotification) error {
	if !d.notificationsReady.Load() {
		return errors.New("desktop host: system notifications are unavailable")
	}
	if err := bridge.ValidateNotification(notification); err != nil {
		return fmt.Errorf("desktop host: notification: %w", err)
	}
	if err := d.shell.notifications.send(notification); err != nil {
		return fmt.Errorf("desktop host: send notification: %w", err)
	}
	return nil
}

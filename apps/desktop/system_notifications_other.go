//go:build !darwin

package main

import (
	"github.com/Tangerg/flame/apps/desktop/internal/bridge"

	"github.com/egoist/mygo"
)

func (mygoNotifications) authorization() (bridge.NotificationAuthorization, error) {
	if !mygo.NotificationsSupported() {
		return bridge.NotificationsUnsupported, nil
	}
	return bridge.NotificationsGranted, nil
}

func (mygoNotifications) requestAuthorization() error { return nil }

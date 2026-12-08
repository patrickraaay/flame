package main

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework UserNotifications
#import <UserNotifications/UserNotifications.h>
#include <dispatch/dispatch.h>
#include <stdbool.h>

static bool readNotificationAuthorization(int64_t timeout, UNAuthorizationStatus *status) {
	@autoreleasepool {
		dispatch_semaphore_t done = dispatch_semaphore_create(0);
		__block UNAuthorizationStatus current;
		[[UNUserNotificationCenter currentNotificationCenter] getNotificationSettingsWithCompletionHandler:^(UNNotificationSettings *settings) {
			current = settings.authorizationStatus;
			dispatch_semaphore_signal(done);
		}];
		if (dispatch_semaphore_wait(done, dispatch_time(DISPATCH_TIME_NOW, timeout)) != 0) return false;
		*status = current;
		return true;
	}
}

static bool requestNotificationPermission(int64_t timeout) {
	@autoreleasepool {
		dispatch_semaphore_t done = dispatch_semaphore_create(0);
		__block bool answered = false;
		[[UNUserNotificationCenter currentNotificationCenter] requestAuthorizationWithOptions:(UNAuthorizationOptionAlert | UNAuthorizationOptionSound | UNAuthorizationOptionBadge) completionHandler:^(BOOL granted, NSError *error) {
			answered = true;
			dispatch_semaphore_signal(done);
		}];
		return dispatch_semaphore_wait(done, dispatch_time(DISPATCH_TIME_NOW, timeout)) == 0 && answered;
	}
}
*/
import "C"

import (
	"context"
	"fmt"
	"time"

	"github.com/Tangerg/flame/apps/desktop/internal/bridge"
)

const notificationSettingsReadTimeout = 15 * time.Second

func (mygoNotifications) authorization() (bridge.NotificationAuthorization, error) {
	var status C.UNAuthorizationStatus
	if !C.readNotificationAuthorization(C.int64_t(notificationSettingsReadTimeout), &status) {
		return "", context.DeadlineExceeded
	}
	switch status {
	case C.UNAuthorizationStatusNotDetermined:
		return bridge.NotificationsUndecided, nil
	case C.UNAuthorizationStatusDenied:
		return bridge.NotificationsDenied, nil
	case C.UNAuthorizationStatusAuthorized, C.UNAuthorizationStatusProvisional:
		return bridge.NotificationsGranted, nil
	default:
		return "", fmt.Errorf("unexpected notification authorization status %d", status)
	}
}

// The OS decides when it asks; the answer is read back by authorization.
func (mygoNotifications) requestAuthorization() error {
	if !C.requestNotificationPermission(C.int64_t(notificationSettingsReadTimeout)) {
		return context.DeadlineExceeded
	}
	return nil
}

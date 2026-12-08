//go:build !darwin

package main

// Only macOS puts window controls over the app's own content; elsewhere nothing
// needs to be reserved.

func nativeWindowChrome(uintptr) (controlsCentreY, controlsInlineEnd float64, measured bool) {
	return 0, 0, false
}

//go:build windows

package notify

import "log"

// Notifications are delivered directly inside the desktop app UI (Web Notifications API)
// to avoid spawning hidden PowerShell processes that trigger Windows Defender false positives.
func Send(title, message string) {
	log.Printf("[NOTIFY] %s: %s", title, message)
}

//go:build !windows

package notify

import "log"

func Send(title, message string) {
	log.Printf("[NOTIFY] %s: %s", title, message)
}

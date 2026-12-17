package desktop

import (
	"errors"
	"fmt"
	"time"
)

// AppKit activates the previous app asynchronously. If the configured delay
// was too short, wait only until that app is frontmost, then send Cmd(+Shift)+V.
func pasteWhenFocused(pid int, shortcut string, frontmost func() int, post func(int, bool) error) error {
	if pid <= 0 {
		return errors.New("no previous application to paste into")
	}
	deadline := time.Now().Add(250 * time.Millisecond)
	for frontmost() != pid {
		if !time.Now().Before(deadline) {
			return fmt.Errorf("application %d did not regain focus", pid)
		}
		time.Sleep(5 * time.Millisecond)
	}
	return post(pid, shortcut == PasteCtrlShiftV)
}

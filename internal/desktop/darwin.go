//go:build darwin

// Focus restoration uses AppKit. Auto-paste uses Core Graphics and
// requires Accessibility permission only when sending keyboard events.
package desktop

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework CoreGraphics
#import <Cocoa/Cocoa.h>
#import <Carbon/Carbon.h>
#import <CoreGraphics/CoreGraphics.h>

static int skkFrontmostPID(void) {
    __block int pid = 0;
    void (^capture)(void) = ^{
        NSRunningApplication *app = [[NSWorkspace sharedWorkspace] frontmostApplication];
        if (app && app.processIdentifier != [[NSProcessInfo processInfo] processIdentifier]) {
            pid = app.processIdentifier;
        }
    };
    if ([NSThread isMainThread]) capture();
    else dispatch_sync(dispatch_get_main_queue(), capture);
    return pid;
}

static void skkRestoreFocus(int pid) {
    dispatch_async(dispatch_get_main_queue(), ^{
        NSRunningApplication *app = [NSRunningApplication runningApplicationWithProcessIdentifier:pid];
        if (app && pid != [[NSProcessInfo processInfo] processIdentifier]) {
            [app activateWithOptions:NSApplicationActivateIgnoringOtherApps];
        }
    });
}

static bool skkPostPaste(int pid, bool shift) {
    CGEventFlags flags = kCGEventFlagMaskCommand;
    if (shift) flags |= kCGEventFlagMaskShift;

    // Allocate both events before posting so a failure can't leave V down.
    CGEventRef down = CGEventCreateKeyboardEvent(NULL, kVK_ANSI_V, true);
    CGEventRef up = CGEventCreateKeyboardEvent(NULL, kVK_ANSI_V, false);
    if (!down || !up) {
        if (down) CFRelease(down);
        if (up) CFRelease(up);
        return false;
    }
    CGEventSetFlags(down, flags);
    CGEventSetFlags(up, flags);
    // Keep both events directed at the original app even if focus changes.
    CGEventPostToPid(pid, down);
    CGEventPostToPid(pid, up);
    CFRelease(down);
    CFRelease(up);
    return true;
}
*/
import "C"

import (
	"errors"
	"sync"
)

type Darwin struct {
	mu  sync.Mutex
	pid int
}

func newPlatform() Platform { return &Darwin{} }

func (*Darwin) Name() string { return "darwin" }

func frontmostPID() int { return int(C.skkFrontmostPID()) }

// RememberFocus snapshots the frontmost application, excluding ourselves.
func (d *Darwin) RememberFocus() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.pid = frontmostPID()
}

// RestoreFocus reactivates the remembered application without reopening us.
func (d *Darwin) RestoreFocus() {
	d.mu.Lock()
	pid := d.pid
	d.mu.Unlock()

	if pid != 0 {
		C.skkRestoreFocus(C.int(pid))
	}
}

func (d *Darwin) PasteKeys(shortcut string) error {
	d.mu.Lock()
	pid := d.pid
	d.pid = 0
	d.mu.Unlock()

	return pasteWhenFocused(pid, shortcut, frontmostPID, postPaste)
}

func postPaste(pid int, shift bool) error {
	if !bool(C.CGPreflightPostEventAccess()) && !bool(C.CGRequestPostEventAccess()) {
		return errors.New("allow Accessibility access in System Settings > Privacy & Security > Accessibility to enable auto-paste")
	}
	if !bool(C.skkPostPaste(C.int(pid), C.bool(shift))) {
		return errors.New("could not create Core Graphics keyboard events")
	}
	return nil
}

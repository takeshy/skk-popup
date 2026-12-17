package desktop

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestPasteWhenFocused(t *testing.T) {
	for _, tc := range []struct {
		name     string
		shortcut string
		shift    bool
		delayed  bool
	}{
		{"Cmd+V", PasteCtrlV, false, false},
		{"Cmd+Shift+V after activation", PasteCtrlShiftV, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				start := time.Now()
				frontmost := func() int {
					if tc.delayed && time.Since(start) < 15*time.Millisecond {
						return 0
					}
					return 42
				}
				calls := 0
				post := func(pid int, shift bool) error {
					calls++
					if pid != 42 || frontmost() != pid || shift != tc.shift {
						t.Fatalf("unexpected paste to pid %d with shift=%v", pid, shift)
					}
					return nil
				}
				if err := pasteWhenFocused(42, tc.shortcut, frontmost, post); err != nil {
					t.Fatal(err)
				}
				if calls != 1 || (!tc.delayed && time.Since(start) != 0) {
					t.Fatalf("posted %d times in %v", calls, time.Since(start))
				}
			})
		})
	}
}

func TestPasteSkipsUnknownOrUnfocusedTarget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		post := func(int, bool) error {
			t.Fatal("posted to an unconfirmed target")
			return nil
		}
		for _, pid := range []int{0, 42} {
			start := time.Now()
			err := pasteWhenFocused(pid, PasteCtrlV, func() int { return 7 }, post)
			if err == nil || time.Since(start) > 250*time.Millisecond {
				t.Fatalf("pid %d: got %v after %v", pid, err, time.Since(start))
			}
		}
	})
}

func TestPasteReportsPostFailure(t *testing.T) {
	denied := errors.New("permission denied")
	err := pasteWhenFocused(42, PasteCtrlV, func() int { return 42 }, func(int, bool) error { return denied })
	if !errors.Is(err, denied) {
		t.Fatalf("got %v, want %v", err, denied)
	}
}

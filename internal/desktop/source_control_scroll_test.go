package desktop

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// The wheel goes over the panel, beside the activity bar and below the
// fixed header, as a pointer resting on its content.
const (
	sourceControlWheelX = 200
	sourceControlWheelY = 350
)

// wheelSourceControl scrolls the Source Control panel with the pointer over
// it until label can be clicked, then clicks it. Clicking checks that the
// label's center reaches its control, so a failed attempt sends no input and
// the wheel can bring the control into the panel's viewport first. A control
// laid out above the content viewport (the header stays in place) is reached
// upward; one below it, downward.
func wheelSourceControl(t *testing.T, tt *ui.Tester, label string) int {
	t.Helper()
	return wheelSourceControlUnder(t, tt, "Worktrees", label)
}

// wheelSourceControlUnder is wheelSourceControl for a localized header.
func wheelSourceControlUnder(t *testing.T, tt *ui.Tester, headerLabel, label string) int {
	t.Helper()
	header, ok := tt.Find(headerLabel)
	if !ok {
		t.Fatalf("Source Control header %q missing: %v", headerLabel, tt.Texts())
	}
	contentTop := header.Y + header.H + 4
	for notch := 0; notch < 40; notch++ {
		if err := tt.Click(label); err == nil {
			return notch
		}
		dy := float32(120)
		if rect, ok := tt.Find(label); ok && rect.Y+rect.H/2 < contentTop {
			dy = -120
		}
		tt.Wheel(sourceControlWheelX, sourceControlWheelY, 0, dy)
		tt.Advance(250 * time.Millisecond)
		tt.Frame()
	}
	t.Fatalf("wheel-scroll to %q: control never became clickable: %v", label, tt.Texts())
	return 0
}

// scrollSourceControlTop scrolls the panel back to its start. An inner
// bounded list under the pointer may take the first scroll to its own start,
// so repeat until the panel's own offset reaches zero.
func scrollSourceControlTop(t *testing.T, tt *ui.Tester, scroll *ui.ScrollState) {
	t.Helper()
	for attempt := 0; attempt < 10; attempt++ {
		if scroll.Y == 0 {
			return
		}
		tt.Scroll(sourceControlWheelX, sourceControlWheelY, 0, -100000)
		tt.Frame()
	}
	t.Fatalf("Source Control panel did not return to its start: %+v", scroll)
}

// clickMovedControl clicks label again once it has settled. A headless click
// presses and releases at one place; if the frame moves the control between
// the two, the release misses and the click does nothing. Pressing, letting
// the frame settle, then releasing on the control lands the click.
func clickMovedControl(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	rect, ok := tt.Find(label)
	if !ok {
		t.Fatalf("%q missing: %v", label, tt.Texts())
	}
	x, y := rect.X+rect.W/2, rect.Y+rect.H/2
	tt.Press(x, y)
	if settled, ok := tt.Find(label); ok {
		x, y = settled.X+settled.W/2, settled.Y+settled.H/2
	}
	tt.Release(x, y)
}

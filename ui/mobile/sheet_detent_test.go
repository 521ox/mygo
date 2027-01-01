package mobile

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// At a detent below its tallest, a sheet's content ends at the window's
// bottom, not below it, and goes on doing so as a finger drags it there: a
// list scrolls to its last row, and a button at the end shows.
func TestSheetContentEndsInWindow(t *testing.T) {
	open := ui.NewSignal(true)
	scroll := ui.NewScrollState()
	var last, button ui.Element
	tt := ui.NewTester(func() {
		Sheet(open, SheetOptions{Detents: []float32{0.6, 0.92}}, func() {
			ui.ScrollView().TrackScroll(scroll).Style(style.Width(style.Fill), style.Grow(1)).Children(func() {
				ui.Box().Style(style.Height(2000), style.NoShrink(true))
				last = ui.Box().Style(style.Height(40), style.NoShrink(true))
			})
			button = ui.Box().Style(style.Height(50), style.NoShrink(true))
		})
	}, 400, 800)
	defer tt.Close()
	end := func(el ui.Element) float32 { b := el.Bounds(); return b.Y + b.H }
	const safe = 34
	tt.SetInsets(59, 0, safe, 0)
	check := func(when string, atEnd bool) {
		t.Helper()
		if y := end(button); abs(y-(800-safe)) > 1 {
			t.Errorf("%s: the button ends at %v, not %v", when, y, 800-safe)
		}
		if y := end(last); atEnd && abs(y-(800-safe-50)) > 1 {
			t.Errorf("%s: scrolled to the end, the last row ends at %v, not %v", when, y, 800-safe-50)
		}
	}
	advance(tt, 2*time.Second)
	check("opened", false)
	scroll.ScrollTo(0, 5000)
	tt.Frame()
	check("scrolled", true)
	// Up by its grabber to the tall detent, where the list stays at its end,
	// and back down, where it stays at its place.
	from := float32(330)
	for _, to := range []float32{74, 330} {
		tt.FingerDown(ui.Point{X: 200, Y: from})
		for i := 1; i <= 16; i++ {
			tt.FingerMove(ui.Point{X: 200, Y: from + (to-from)*float32(i)/16})
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
			check("dragged", to < from)
		}
		advance(tt, 200*time.Millisecond)
		tt.FingerUp(ui.Point{X: 200, Y: to})
		advance(tt, 2*time.Second)
		check("let go", to < from)
		from = to
	}
	scroll.ScrollTo(0, 5000)
	tt.Frame()
	check("scrolled again", true)
	if !open.Peek() {
		t.Error("it closed")
	}
	if tt.FrameRequested() {
		t.Error("at rest, it asks for frames")
	}
}

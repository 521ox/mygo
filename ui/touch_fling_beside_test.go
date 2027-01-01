package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// flingList is a list 300 high between a button over it and a text input
// under it, with a button floating over its corner.
type flingList struct {
	tt                 *Tester
	sv                 Element
	back, row, floated int
	focused            bool
}

func newFlingList(t *testing.T) *flingList {
	f := &flingList{}
	note := NewSignal("")
	f.tt = NewTester(func() {
		Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			Button("Back").OnClick(func() { f.back++ }).Style(style.Height(50), style.NoShrink(true))
			Box().Style(style.Position(style.Relative), style.Width(300), style.Height(300), style.NoShrink(true)).Children(func() {
				f.sv = ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
					for range 200 {
						Button("Row").OnClick(func() { f.row++ }).Style(style.Height(50), style.NoShrink(true))
					}
				})
				Button("Up").OnClick(func() { f.floated++ }).Style(style.Position(style.Absolute), style.Right(10), style.Bottom(10), style.Width(50), style.Height(50))
			})
			TextInput(note).Label("Note").OnFocus(func(on bool) { f.focused = on }).Style(style.Height(50), style.NoShrink(true))
		})
	}, 300, 400)
	t.Cleanup(f.tt.Close)
	f.tt.Frame()
	return f
}

// fling throws the list on, and leaves it going.
func (f *flingList) fling(t *testing.T) {
	t.Helper()
	f.tt.FingerDown(Point{100, 300})
	for i := range 6 {
		f.tt.Advance(16 * time.Millisecond)
		f.tt.FingerMove(Point{100, 300 - float32(i+1)*25})
	}
	f.tt.FingerUp(Point{100, 150})
	f.tt.Advance(100 * time.Millisecond)
	if !f.tt.e.touch.(*fingers).fl.on {
		t.Fatal("the list does not fling")
	}
}

func (f *flingList) tap(p Point) {
	f.tt.FingerDown(p)
	f.tt.Advance(50 * time.Millisecond)
	f.tt.FingerUp(p)
	f.tt.Frame()
}

// TestTapBesideFling: as content flings, a finger that lands beside it
// presses what it lands on, the first time, and the content goes on, as
// UIScrollView and RecyclerView stop alone for a finger on them. One that
// lands on the content stops it, and taps nothing.
func TestTapBesideFling(t *testing.T) {
	for _, kind := range []overscroll{overscrollBounce, overscrollStretch} {
		withOverscroll(t, kind)
		for _, tc := range []struct {
			name string
			at   Point
			took func(f *flingList) bool
		}{
			{"a button over the list", Point{100, 25}, func(f *flingList) bool { return f.back == 1 }},
			{"a button floating over its corner", Point{265, 315}, func(f *flingList) bool { return f.floated == 1 }},
			{"a text input under it", Point{100, 375}, func(f *flingList) bool { return f.focused }},
		} {
			f := newFlingList(t)
			f.fling(t)
			before, _ := scrollOf(f.tt, f.sv)
			f.tap(tc.at)
			if !tc.took(f) {
				t.Errorf("%v: %s: the tap did nothing", kind, tc.name)
			}
			if f.row != 0 {
				t.Errorf("%v: %s: the tap pressed a row", kind, tc.name)
			}
			f.tt.Advance(100 * time.Millisecond)
			if y, _ := scrollOf(f.tt, f.sv); y <= before {
				t.Errorf("%v: %s: the list stopped at %v", kind, tc.name, y)
			}
		}

		f := newFlingList(t)
		f.fling(t)
		f.tap(Point{100, 200})
		at, _ := scrollOf(f.tt, f.sv)
		f.tt.Advance(200 * time.Millisecond)
		if y, _ := scrollOf(f.tt, f.sv); y != at || f.row != 0 || f.tt.e.touch.(*fingers).fl.on {
			t.Errorf("%v: a finger on the list leaves it going from %v to %v, %d rows pressed", kind, at, y, f.row)
		}
		f.tap(Point{100, 200})
		if f.row != 1 {
			t.Errorf("%v: the tap after the stop pressed %d rows", kind, f.row)
		}
	}
}

// TestTapBesideFlingRemovesIt: a tap beside what flings that takes it
// away, as a back button does a page, ends the fling: the container that
// comes in its place does not go on with it.
func TestTapBesideFlingRemovesIt(t *testing.T) {
	withOverscroll(t, overscrollBounce)
	page := NewSignal(0)
	var sv Element
	tt := NewTester(func() {
		Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			Button("Back").OnClick(func() { page.Set(1) }).Style(style.Height(50), style.NoShrink(true))
			Dynamic(func() {
				page.Get()
				sv = ScrollView().Style(style.Width(300), style.Height(300)).Children(func() {
					Box().Style(style.Height(9000), style.NoShrink(true))
				})
			})
		})
	}, 300, 400)
	t.Cleanup(tt.Close)
	tt.Frame()
	f := &flingList{tt: tt, sv: sv}
	f.fling(t)
	was := sv
	f.tap(Point{100, 25})
	if sv == was {
		t.Fatal("the tap did not change the page")
	}
	tt.Advance(200 * time.Millisecond)
	if y, _ := scrollOf(tt, sv); y != 0 || tt.e.touch.(*fingers).fl.on {
		t.Errorf("the page that came in flings on, to %v", y)
	}
}

// TestTapBesideFlingInside: a row that scrolls across in a list flings;
// a finger on the list beside the row leaves it going and taps, and one on
// the row stops it. A finger on the row stops the list flinging around it.
func TestTapBesideFlingInside(t *testing.T) {
	withOverscroll(t, overscrollBounce)
	var row, list Element
	taps, chips := 0, 0
	tt := NewTester(func() {
		list = ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			row = Row().Style(style.Overflow(style.ScrollX), style.Width(300), style.Height(100), style.NoShrink(true)).Children(func() {
				for range 60 {
					Button("Chip").OnClick(func() { chips++ }).Style(style.Width(100), style.Height(100), style.NoShrink(true))
				}
			})
			for range 100 {
				Button("Row").OnClick(func() { taps++ }).Style(style.Height(50), style.NoShrink(true))
			}
		})
	}, 300, 400)
	t.Cleanup(tt.Close)
	tt.Frame()
	fl := &flingList{tt: tt}
	across := func() {
		tt.FingerDown(Point{250, 50})
		for i := range 6 {
			tt.Advance(16 * time.Millisecond)
			tt.FingerMove(Point{250 - float32(i+1)*25, 50})
		}
		tt.FingerUp(Point{100, 50})
		tt.Advance(50 * time.Millisecond)
	}
	across()
	x0 := tt.e.x(row.id).scroll.scrollX
	fl.tap(Point{100, 200})
	if x := tt.e.x(row.id).scroll.scrollX; taps != 1 || x <= x0 {
		t.Errorf("beside the row: %d taps, the row at %v from %v", taps, x, x0)
	}
	fl.tap(Point{100, 50})
	x0 = tt.e.x(row.id).scroll.scrollX
	tt.Advance(100 * time.Millisecond)
	if x := tt.e.x(row.id).scroll.scrollX; chips != 0 || x != x0 {
		t.Errorf("on the row: %d chips tapped, the row at %v from %v", chips, x, x0)
	}

	tt.FingerDown(Point{100, 300})
	for i := range 3 {
		tt.Advance(16 * time.Millisecond)
		tt.FingerMove(Point{100, 300 - float32(i+1)*12})
	}
	tt.FingerUp(Point{100, 264})
	tt.Advance(16 * time.Millisecond)
	fl.tap(Point{100, 30})
	y0, _ := scrollOf(tt, list)
	tt.Advance(100 * time.Millisecond)
	if y, _ := scrollOf(tt, list); y0 == 0 || y != y0 || chips != 0 {
		t.Errorf("on the row as the list flings: %d chips tapped, the list at %v from %v", chips, y, y0)
	}
}

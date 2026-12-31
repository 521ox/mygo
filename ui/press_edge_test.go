package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// TestPressAtTheEdgeOfWhatShrinks: what shrinks as it is pressed is clicked
// by a press at its edge, with a transition of its pose or without, and not
// by a release out of its box.
func TestPressAtTheEdgeOfWhatShrinks(t *testing.T) {
	for name, animate := range map[string]style.Attr{
		"at once":  {},
		"animated": Animate(&Transition{Animation: Snappy, Pose: true}),
	} {
		t.Run(name, func(t *testing.T) {
			clicks := 0
			tt := NewTester(func() {
				Box().Style(style.Width(300), style.Height(200), style.X(20)).Children(func() {
					Box().Style(style.Position(style.Absolute), style.Left(30), style.Top(50), style.Width(100), style.Height(40),
						style.Pressed(style.Scale(0.9)), animate).Role(RoleButton).Label("Save").OnClick(func() { clicks++ })
				})
			}, 300, 200)
			defer tt.Close()
			tt.Frame()
			press := func(finger bool, down, up Point) int {
				was := clicks
				if finger {
					tt.FingerDown(down)
					tt.Advance(180 * time.Millisecond)
					tt.FingerUp(up)
				} else {
					tt.Press(down, 0)
					tt.Advance(180 * time.Millisecond)
					tt.Release(up)
				}
				tt.Advance(time.Second)
				return clicks - was
			}
			// It shows from 50 to 150, and from 55 to 145 as it is pressed.
			for _, finger := range []bool{true, false} {
				for _, at := range []Point{{51, 70}, {149, 70}, {100, 51}, {100, 89}, {100, 70}} {
					if n := press(finger, at, at); n != 1 {
						t.Errorf("finger %v: a press at %v clicks it %d times", finger, at, n)
					}
				}
				if n := press(finger, Point{52, 70}, Point{47, 70}); n != 0 {
					t.Errorf("finger %v: a release out of its box clicks it", finger)
				}
			}
		})
	}
}

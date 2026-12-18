package gabagool

import (
	"testing"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
)

// drawScreen lays out and draws a screen's root on a software renderer the
// size of the screen, and returns the renderer to read pixels from.
func drawScreen(t *testing.T, s Screen, w, h int32) *sdl.Renderer {
	t.Helper()
	surface, err := sdl.CreateRGBSurfaceWithFormat(0, w, h, 32, uint32(sdl.PIXELFORMAT_RGBA32))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(surface.Free)
	r, err := sdl.CreateSoftwareRenderer(surface)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Destroy() })
	t.Cleanup(internal.ResetTextCache)
	s.Tick(testFrame)
	root := s.Root()
	root.Layout(sdl.FRect{W: float32(w), H: float32(h)})
	root.Update(testFrame)
	r.SetDrawColor(0, 0, 0, 255)
	r.Clear()
	r.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
	root.Draw(internal.NewDrawer(r))
	return r
}

var fieldColor = sdl.Color{R: 6, G: 11, B: 22, A: 255}

func sameRGB(a, b sdl.Color) bool { return a.R == b.R && a.G == b.G && a.B == b.B }

func TestListBackgroundColorFillsTheScreenWithoutATheme(t *testing.T) {
	opts := testOptions(2)
	opts.BackgroundColor = fieldColor
	s := newTestScreen(t, opts)
	r := drawScreen(t, s, 640, 480)
	if c := readPixel(t, r, 630, 300); !sameRGB(c, fieldColor) {
		t.Fatalf("background %+v, want %+v", c, fieldColor)
	}
}

func TestListWithoutBackgroundColorStaysBlack(t *testing.T) {
	s := newTestScreen(t, testOptions(2))
	r := drawScreen(t, s, 640, 480)
	if c := readPixel(t, r, 630, 300); !sameRGB(c, sdl.Color{}) {
		t.Fatalf("background %+v, want black", c)
	}
}

func TestOptionsListBackgroundColorFillsTheScreen(t *testing.T) {
	useTestUI(t)
	items := []ItemWithOptions{{Item: MenuItem{Text: "One"}, Options: []Option{{DisplayName: "On", Value: 1}}}}
	s := NewOptionsListScreen("Title", OptionListSettings{BackgroundColor: fieldColor}, items)
	r := drawScreen(t, s, 640, 480)
	if c := readPixel(t, r, 630, 300); !sameRGB(c, fieldColor) {
		t.Fatalf("background %+v, want %+v", c, fieldColor)
	}
}

func TestOptionsListPickerKeepsTheBackgroundColor(t *testing.T) {
	useTestUI(t)
	items := []ItemWithOptions{{Item: MenuItem{Text: "One"}, Options: []Option{{DisplayName: "On", Value: 1}, {DisplayName: "Off", Value: 0}}}}
	s := NewOptionsListScreen("Title", OptionListSettings{BackgroundColor: fieldColor}, items)
	var got ListOptions
	s.list = func(o ListOptions) (*ListResult, error) {
		got = o
		return nil, ErrCancelled
	}
	s.showListPicker()
	if !sameRGB(got.BackgroundColor, fieldColor) {
		t.Fatalf("picker background %+v, want %+v", got.BackgroundColor, fieldColor)
	}
}

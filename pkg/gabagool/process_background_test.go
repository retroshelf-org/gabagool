package gabagool

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
)

func solidPNG(t *testing.T, c color.NRGBA) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 64, 48))
	for y := 0; y < 48; y++ {
		for x := 0; x < 64; x++ {
			img.SetNRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestProcessDrawsTheBackgroundImageAcrossTheWindow(t *testing.T) {
	useRunWindow(t)
	card := color.NRGBA{R: 200, G: 40, B: 90, A: 255}
	s := NewProcessScreen("", ProcessMessageOptions{
		BackgroundImageBytes: solidPNG(t, card),
		BackgroundColor:      sdl.Color{R: 10, G: 20, B: 120},
		FooterHelpItems:      []FooterHelpItem{{ButtonName: "B", HelpText: "Quit"}},
	}, func() (int, error) { return 0, nil })
	defer s.Close()
	if s.image != nil {
		t.Fatal("a background image must not be laid out as the screen's image")
	}
	root := s.Root()
	root.Layout(sdl.FRect{W: 640, H: 480})
	renderer := internal.GetWindow().Renderer
	renderer.SetDrawColor(0, 0, 0, 255)
	renderer.Clear()
	renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
	root.Draw(internal.NewDrawer(renderer))
	for _, p := range [][2]int32{{1, 1}, {638, 1}, {1, 478}, {320, 240}} {
		got := readPixel(t, renderer, p[0], p[1])
		if got.R != card.R || got.G != card.G || got.B != card.B {
			t.Fatalf("pixel %v = %v, want the background image %v", p, got, card)
		}
	}
}

func TestProcessCloseFreesTheBackgroundImage(t *testing.T) {
	useRunWindow(t)
	s := NewProcessScreen("", ProcessMessageOptions{
		BackgroundImageBytes: solidPNG(t, color.NRGBA{A: 255}),
	}, func() (int, error) { return 0, nil })
	if s.background.image == nil {
		t.Fatal("background image not loaded")
	}
	s.Close()
	if s.background.image != nil {
		t.Fatal("background image kept after Close")
	}
}

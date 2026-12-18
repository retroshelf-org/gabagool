package ui

import (
	"testing"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
)

func TestSubtitledListHasTallerEvenRows(t *testing.T) {
	l := newTestList(t, 4, 0)
	l.SecondaryFont = internal.LoadTestFont(12)
	plain := l.RowPitch()
	l.State.Items[2].Subtitle = "a second line"
	if got, want := l.RowPitch(), plain+float32(l.SecondaryFont.Height()); got != want {
		t.Fatalf("row pitch %v, want %v", got, want)
	}
	l.Layout(sdl.FRect{W: 600, H: 540})
	settle(l)
	if pill := l.pillRect(); pill.H != l.rowHeight() {
		t.Fatalf("pill height %v, want the row's %v", pill.H, l.rowHeight())
	}
}

func TestRowWithDetailHasAFullWidthPill(t *testing.T) {
	l := newTestList(t, 3, 0)
	l.Layout(sdl.FRect{W: 600, H: 540})
	settle(l)
	short := l.pillRect().W
	l.State.Items[0].Detail = "7 min ago"
	settle(l)
	if got := l.pillRect().W; got != l.maxPillW() || got <= short {
		t.Fatalf("pill width %v, want the full %v (was %v)", got, l.maxPillW(), short)
	}
}

func TestDetailTakesItsWidthFromTheRowText(t *testing.T) {
	surface, err := sdl.CreateRGBSurfaceWithFormat(0, 600, 300, 32, uint32(sdl.PIXELFORMAT_RGBA32))
	if err != nil {
		t.Fatal(err)
	}
	defer surface.Free()
	r, err := sdl.CreateSoftwareRenderer(surface)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Destroy()
	t.Cleanup(internal.ResetTextCache)
	l := newTestList(t, 1, 0)
	l.SecondaryFont = internal.LoadTestFont(12)
	l.Layout(sdl.FRect{W: 600, H: 300})
	settle(l)
	w := l.drawDetail(internal.NewDrawer(r), r, MenuItem{Detail: "21 min ago"}, false, 0)
	tw, _ := sizeText(l.SecondaryFont, "21 min ago")
	if want := tw + T().TextPaddingX; w != want {
		t.Fatalf("detail takes %v, want its text and padding %v", w, want)
	}
}

func TestSecondaryTextIsMutedOffThePillAndSoftOnIt(t *testing.T) {
	prev := internal.GetTheme()
	internal.SetTheme(internal.DefaultTheme())
	t.Cleanup(func() { internal.SetTheme(prev) })
	theme := internal.GetTheme()
	if c := secondaryColor(false); c.R != theme.TextColor.R || c.A >= theme.TextColor.A {
		t.Fatalf("off the pill %+v, want muted text colour", c)
	}
	if c := secondaryColor(true); c.R != theme.HighlightedTextColor.R || c.A >= 255 {
		t.Fatalf("on the pill %+v, want softened highlighted text", c)
	}
}

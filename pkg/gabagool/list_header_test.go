package gabagool

import (
	"testing"
	"time"

	"github.com/veandco/go-sdl2/sdl"
)

var panelColor = sdl.Color{R: 12, G: 20, B: 36, A: 255}

func headerOptions(h *ListHeader) ListOptions {
	opts := testOptions(4)
	opts.Header = h
	return opts
}

func TestListHeaderSitsBetweenTheTitleAndTheRows(t *testing.T) {
	plain := newTestScreen(t, testOptions(4))
	s := newTestScreen(t, headerOptions(&ListHeader{Title: "Saves synced", Lines: []string{"Last synced 2 minutes ago"}, BackgroundColor: panelColor}))
	header := s.header.rect
	if header.H <= 0 || header.Y <= 0 {
		t.Fatalf("header laid out at %+v", header)
	}
	if top := s.List.RowTop(0); top < header.Y+header.H {
		t.Fatalf("first row at %v, inside the header %+v", top, header)
	}
	if s.List.RowTop(0) <= plain.List.RowTop(0) {
		t.Fatalf("rows start at %v with a header, %v without", s.List.RowTop(0), plain.List.RowTop(0))
	}
	if s.List.State.PageSize >= plain.List.State.PageSize {
		t.Fatalf("page of %d rows with a header, %d without", s.List.State.PageSize, plain.List.State.PageSize)
	}
}

func TestListHeaderDrawsItsPanel(t *testing.T) {
	s := newTestScreen(t, headerOptions(&ListHeader{Title: "Saves synced", BackgroundColor: panelColor}))
	r := drawScreen(t, s, 640, 480)
	h := s.header.rect
	if c := readPixel(t, r, int32(h.X+h.W-4), int32(h.Y+h.H/2)); !sameRGB(c, panelColor) {
		t.Fatalf("panel edge %+v, want %+v", c, panelColor)
	}
}

func TestListHeaderWrapsLongLinesAndGrows(t *testing.T) {
	short := newTestScreen(t, headerOptions(&ListHeader{Title: "T", Lines: []string{"short"}}))
	long := newTestScreen(t, headerOptions(&ListHeader{Title: "T", Lines: []string{"a line long enough that it has to wrap onto another line inside the header panel"}}))
	if long.header.rect.H <= short.header.rect.H {
		t.Fatalf("wrapped header %v tall, one-line header %v", long.header.rect.H, short.header.rect.H)
	}
}

func TestListHeaderSpinnerTurnsWithTheClock(t *testing.T) {
	s := newTestScreen(t, headerOptions(&ListHeader{Title: "Syncing…", Spinning: true, IconColor: panelColor}))
	clock := time.Unix(0, 0)
	s.header.now = func() time.Time { return clock }
	icon := func() []byte {
		r := drawScreen(t, s, 640, 480)
		h := s.header.rect
		return snapshot(t, r, sdl.Rect{X: int32(h.X), Y: int32(h.Y), W: int32(h.H), H: int32(h.H)})
	}
	before := icon()
	clock = clock.Add(spinnerTurn / 4)
	if after := icon(); string(before) == string(after) {
		t.Fatal("the ring did not turn")
	}
}

func TestRefreshReplacesTheHeader(t *testing.T) {
	opts := headerOptions(&ListHeader{Title: "Before"})
	opts.Refresh = refreshing(ListUpdate{Items: testItems(4), Header: &ListHeader{Title: "After"}})
	s := newTestScreen(t, opts)
	if s.header.header == nil || s.header.header.Title != "After" {
		t.Fatalf("header %+v, want the update's", s.header.header)
	}
}

func TestListWithoutAHeaderGivesItNoRoom(t *testing.T) {
	s := newTestScreen(t, testOptions(4))
	if s.header.rect.H != 0 {
		t.Fatalf("no header, but it was laid out %+v", s.header.rect)
	}
}

package gabagool

import (
	"strings"
	"testing"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
)

func cardSettings() SelectionMessageSettings {
	return SelectionMessageSettings{
		Title: "Is this the game?", TitleNote: "1 of 3", Buttons: true, Vertical: true, BackgroundColor: fieldColor,
		Lines: []MessageLine{
			{Text: "Pokemon Emerald", Size: MessageSizeLarge},
			{Text: "Is this the game on this handheld?", Gap: 28},
			{Text: "Pokemon - Emerald Version (USA, Europe).gba", Size: MessageSizeSmall, Gap: 6},
		},
	}
}

func TestCardButtonsStopAtTheEnds(t *testing.T) {
	h := newSelectionHarness(t, 2, cardSettings())
	h.press(constants.VirtualButtonLeft)
	if h.s.carousel.selected != 0 {
		t.Fatalf("left from the first button went to %d", h.s.carousel.selected)
	}
	h.press(constants.VirtualButtonRight)
	h.press(constants.VirtualButtonRight)
	if h.s.carousel.selected != 1 {
		t.Fatalf("right past the last button went to %d", h.s.carousel.selected)
	}
}

func TestVerticalCardEndsOnUpAndDownAsAMove(t *testing.T) {
	for b, want := range map[constants.VirtualButton]int{constants.VirtualButtonUp: -1, constants.VirtualButtonDown: 1} {
		h := newSelectionHarness(t, 2, cardSettings())
		h.press(constants.VirtualButtonRight)
		if o := h.press(b); !o.Done {
			t.Fatalf("button %v did not end the message", b)
		}
		res, err := h.s.Result()
		if err != nil {
			t.Fatal(err)
		}
		if res.Moved != want || res.SelectedIndex != 1 {
			t.Fatalf("button %v: %+v", b, res)
		}
	}
}

func TestConfirmedCardHasNoMove(t *testing.T) {
	h := newSelectionHarness(t, 2, cardSettings())
	h.press(constants.VirtualButtonA)
	res, err := h.s.Result()
	if err != nil || res.Moved != 0 {
		t.Fatalf("%+v %v", res, err)
	}
}

func TestUpAndDownDoNothingWithoutVertical(t *testing.T) {
	settings := cardSettings()
	settings.Vertical = false
	h := newSelectionHarness(t, 2, settings)
	if o := h.press(constants.VirtualButtonDown); o.Done {
		t.Fatal("down ended a message that isn't vertical")
	}
}

func TestCardLinesStepDownWhenTheyDoNotFit(t *testing.T) {
	settings := cardSettings()
	settings.Lines = append(settings.Lines, MessageLine{Text: strings.Repeat("a long note that wraps ", 12), Size: MessageSizeLarge})
	h := newSelectionHarness(t, 2, settings)
	room := float32(220)
	full := h.s.card.fit(560, 10000)
	shrunk := h.s.card.fit(560, room)
	if shrunk >= full {
		t.Fatalf("lines %v tall in little room, %v in plenty", shrunk, full)
	}
	if h.s.card.texts[0].Font == MessageSizeLarge.font() {
		t.Fatal("the large line kept its size")
	}
}

func TestCardDrawsItsBackgroundAndFooterMaskInItsColour(t *testing.T) {
	h := newSelectionHarness(t, 2, cardSettings())
	r := drawScreen(t, h.s, 640, 480)
	if c := readPixel(t, r, 2, 240); !sameRGB(c, fieldColor) {
		t.Fatalf("background %+v, want %+v", c, fieldColor)
	}
	if c := readPixel(t, r, 320, 478); !sameRGB(c, fieldColor) {
		t.Fatalf("under the footer %+v, want %+v", c, fieldColor)
	}
}

func TestPlainSelectionStillUsesTheCarousel(t *testing.T) {
	h := newSelectionHarness(t, 3, SelectionMessageSettings{})
	if h.s.card != nil {
		t.Fatal("a message without a title, lines or buttons became a card")
	}
	h.press(constants.VirtualButtonLeft)
	if h.s.carousel.selected != 2 {
		t.Fatalf("carousel did not wrap: %d", h.s.carousel.selected)
	}
}

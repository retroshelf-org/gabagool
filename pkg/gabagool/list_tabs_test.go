package gabagool

import (
	"fmt"
	"testing"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

// tabbed is a list of three tabs; tab i has i+2 rows named for it.
func tabbed(shown *int) ListOptions {
	rows := func(tab int) []MenuItem {
		out := make([]MenuItem, tab+2)
		for i := range out {
			out[i] = MenuItem{Text: fmt.Sprintf("tab %d row %d", tab, i)}
		}
		return out
	}
	tabs := []ListTab{{Label: "One"}, {Label: "Two", Count: 3}, {Label: "Three"}}
	opts := testOptions(0)
	opts.Items, opts.Tabs, opts.SelectedTab = rows(*shown), tabs, *shown
	opts.OnTabChange = func(tab int) ListUpdate {
		*shown = tab
		return ListUpdate{Items: rows(tab), Tabs: tabs, SelectedTab: tab, FooterHelpItems: []FooterHelpItem{{ButtonName: "A", HelpText: fmt.Sprint("tab ", tab)}}}
	}
	return opts
}

func TestR1AndRightShowTheNextTabInPlace(t *testing.T) {
	for _, b := range []constants.VirtualButton{constants.VirtualButtonR1, constants.VirtualButtonRight} {
		shown := 0
		s := newTestScreen(t, tabbed(&shown))
		pressButton(s, constants.VirtualButtonDown)
		if o := pressButton(s, b); o.Done {
			t.Fatalf("button %v ended the list", b)
		}
		if shown != 1 || s.Options.SelectedTab != 1 {
			t.Fatalf("button %v: shown %d, strip on %d", b, shown, s.Options.SelectedTab)
		}
		if st := s.List.State; len(st.Items) != 3 || st.Selected != 0 || st.Items[0].Text != "tab 1 row 0" {
			t.Fatalf("button %v: rows %+v, cursor %d", b, st.Items, st.Selected)
		}
		if s.Footer.Items[0].HelpText != "tab 1" {
			t.Fatalf("footer %+v, want the tab's", s.Footer.Items)
		}
	}
}

func TestL1AndLeftShowThePreviousTab(t *testing.T) {
	for _, b := range []constants.VirtualButton{constants.VirtualButtonL1, constants.VirtualButtonLeft} {
		shown := 2
		s := newTestScreen(t, tabbed(&shown))
		pressButton(s, b)
		if shown != 1 || s.Options.SelectedTab != 1 {
			t.Fatalf("button %v: shown %d", b, shown)
		}
	}
}

func TestTabsStopAtTheEndsWithoutPaging(t *testing.T) {
	shown := 0
	opts := tabbed(&shown)
	s := newTestScreen(t, opts)
	pressButton(s, constants.VirtualButtonDown)
	pressButton(s, constants.VirtualButtonLeft)
	if shown != 0 || s.List.State.Selected != 1 {
		t.Fatalf("left on the first tab: shown %d, cursor %d", shown, s.List.State.Selected)
	}
}

func TestAHeldDirectionDoesNotRunThroughTheTabs(t *testing.T) {
	shown := 0
	s := newTestScreen(t, tabbed(&shown))
	pressButton(s, constants.VirtualButtonRight)
	s.HandleInput(ui.Event{Button: constants.VirtualButtonRight, Pressed: true, Repeat: true})
	if shown != 1 {
		t.Fatalf("a held right went to tab %d", shown)
	}
}

func TestAChoosesFromTheTabShown(t *testing.T) {
	shown := 0
	s := newTestScreen(t, tabbed(&shown))
	pressButton(s, constants.VirtualButtonR1)
	pressButton(s, constants.VirtualButtonDown)
	if o := pressButton(s, constants.VirtualButtonA); !o.Done {
		t.Fatal("A did not choose")
	}
	res, err := s.Result()
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Items[res.Selected[0]].Text; got != "tab 1 row 1" || shown != 1 {
		t.Fatalf("chose %q with tab %d shown", got, shown)
	}
}

func TestListWithoutTabsPagesOnLeftAndRight(t *testing.T) {
	s := newTestScreen(t, testOptions(30))
	pressButton(s, constants.VirtualButtonRight)
	if s.List.State.Selected == 0 {
		t.Fatal("right did not page")
	}
}

func TestMultiSelectKeepsLeftAndRightForPaging(t *testing.T) {
	shown := 1
	opts := tabbed(&shown)
	opts.InitialMultiSelectMode = true
	s := newTestScreen(t, opts)
	pressButton(s, constants.VirtualButtonR1)
	if shown != 1 {
		t.Fatalf("R1 switched to tab %d in multi-select", shown)
	}
}

func TestTabStripSitsAboveTheRows(t *testing.T) {
	shown := 0
	s := newTestScreen(t, tabbed(&shown))
	strip := s.tabs.rect
	if strip.H <= 0 || s.List.RowTop(0) < strip.Y+strip.H {
		t.Fatalf("strip %+v, first row at %v", strip, s.List.RowTop(0))
	}
}

func TestShownTabIsInTheTextColourAndOthersMuted(t *testing.T) {
	useTestUI(t)
	text := tabColor(ListTab{Label: "x"}, true)
	muted := tabColor(ListTab{Label: "x"}, false)
	if text.A <= muted.A || text.R != muted.R {
		t.Fatalf("shown %+v, other %+v", text, muted)
	}
	own := tabColor(ListTab{Label: "x", Color: fieldColor}, false)
	if !sameRGB(own, fieldColor) || own.A != muted.A {
		t.Fatalf("a coloured tab off the strip %+v", own)
	}
}

func TestTabStripDraws(t *testing.T) {
	shown := 0
	s := newTestScreen(t, tabbed(&shown))
	r := drawScreen(t, s, 640, 480)
	strip := s.tabs.rect
	accent := internal.GetTheme().AccentColor
	row := snapshot(t, r, sdl.Rect{X: int32(strip.X), Y: int32(strip.Y + strip.H - 2), W: int32(strip.W), H: 1})
	run := 0
	for i := 0; i+3 < len(row); i += 4 {
		if sameRGB(sdl.Color{R: row[i], G: row[i+1], B: row[i+2]}, accent) {
			run++
		}
	}
	// Wider than the L1 and R1 pills reach down: the underline.
	if run < 40 {
		t.Fatalf("%d accent pixels along the strip's foot, want an underline", run)
	}
}

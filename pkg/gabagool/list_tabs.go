package gabagool

import (
	"fmt"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"
)

// ListTab is one tab of a list's tab strip: its label, a count drawn after
// it when there is one, and a colour that marks it out (the theme's accent
// when unset).
type ListTab struct {
	Label string
	Count int
	Color sdl.Color
}

func (tab ListTab) text() string {
	if tab.Count > 0 {
		return fmt.Sprintf("%s %d", tab.Label, tab.Count)
	}
	return tab.Label
}

func tabsFont() *ttf.Font {
	if internal.Fonts.TinyFont != nil {
		return internal.Fonts.TinyFont
	}
	return internal.Fonts.SmallFont
}

func tabPillFont() *ttf.Font {
	if internal.Fonts.MicroFont != nil {
		return internal.Fonts.MicroFont
	}
	return tabsFont()
}

// listTabsView draws a strip: an L1 pill, the tabs, and an R1 pill at the
// right edge. The shown tab is in the text colour (or its own) and
// underlined; the others are muted.
type listTabsView struct {
	screen *ListScreen
	rect   sdl.FRect
}

func (v *listTabsView) Measure(c ui.Constraints) ui.Size {
	return ui.Size{W: c.MaxW, H: float32(tabsFont().Height()) + ui.T().SpaceL}
}

func (v *listTabsView) Layout(r sdl.FRect) { v.rect = roundRect(r) }

func (v *listTabsView) Update(dt time.Duration) {}

func (v *listTabsView) Draw(d *ui.Drawer) {
	t := ui.T()
	theme := internal.GetTheme()
	renderer := internal.RendererOf(d)
	underline := t.SpaceXS
	pill := func(text string, x float32, alignRight bool) float32 {
		tex, w, h := internal.RenderTextCached(renderer, tabPillFont(), text, theme.ButtonLabelColor)
		if tex == nil {
			return 0
		}
		pw, ph := float32(w)+2*t.SpaceS, float32(h)+2*t.SpaceXS
		if alignRight {
			x -= pw
		}
		y := v.rect.Y + round32((v.rect.H-underline-ph)/2)
		internal.FillRounded(d, sdl.FRect{X: x, Y: y, W: pw, H: ph}, ph/2, theme.AccentColor)
		d.Copy(tex, nil, sdl.FRect{X: x + t.SpaceS, Y: y + t.SpaceXS, W: float32(w), H: float32(h)})
		return pw
	}
	cursor := v.rect.X + pill("L1", v.rect.X, false) + t.SpaceS
	right := v.rect.X + v.rect.W - pill("R1", v.rect.X+v.rect.W, true) - t.SpaceS
	gap := t.SpaceM
	opts := v.screen.Options
	for i, tab := range opts.Tabs {
		tex, w, h := internal.RenderTextCached(renderer, tabsFont(), tab.text(), tabColor(tab, i == opts.SelectedTab))
		if tex == nil {
			continue
		}
		if cursor+float32(w)+2*gap > right {
			break // the rest don't fit
		}
		d.Copy(tex, nil, sdl.FRect{X: cursor + gap, Y: v.rect.Y, W: float32(w), H: float32(h)})
		if i == opts.SelectedTab {
			accent := tab.Color
			if accent.A == 0 {
				accent = theme.AccentColor
			}
			bar := sdl.FRect{X: cursor, Y: v.rect.Y + v.rect.H - underline, W: float32(w) + 2*gap, H: underline}
			internal.FillRounded(d, bar, underline/2, accent)
		}
		cursor += float32(w) + 2*gap
	}
}

// tabColor is a tab label's colour: its own colour, else the text colour,
// muted unless it is the tab shown.
func tabColor(tab ListTab, shown bool) sdl.Color {
	c := internal.GetTheme().TextColor
	if tab.Color.A > 0 {
		c = tab.Color
	}
	if !shown {
		c.A = mutedTextColor().A
	}
	return c
}

// switchTab moves to the tab before or after the shown one on L1/R1 or
// left/right, showing the items OnTabChange gives for it, its cursor on
// its first row. It reports whether the press was the strip's, which it
// never is in a list without tabs.
func (s *ListScreen) switchTab(ev ui.Event) bool {
	o := s.Options
	st := s.state()
	if len(o.Tabs) == 0 || o.OnTabChange == nil || st.MultiSelect || st.Reorder {
		return false
	}
	step := 0
	switch ev.Button {
	case constants.VirtualButtonL1, constants.VirtualButtonLeft:
		step = -1
	case constants.VirtualButtonR1, constants.VirtualButtonRight:
		step = 1
	default:
		return false
	}
	// A held direction doesn't run through the tabs, and at the end of the
	// strip there is nothing to move to and no paging.
	next := o.SelectedTab + step
	if ev.Repeat || next < 0 || next >= len(o.Tabs) {
		return true
	}
	update := o.OnTabChange(next)
	if update.Tabs == nil {
		s.Options.SelectedTab = next
	}
	st.VisibleStart = 0
	s.applyUpdate(update, 0)
	s.List.Snap()
	return true
}

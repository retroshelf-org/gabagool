package gabagool

import (
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"
)

// MessageSize is a MessageLine's text size.
type MessageSize int

const (
	MessageSizeMedium MessageSize = iota
	MessageSizeLarge
	MessageSizeSmall
)

// MessageLine is one line of a SelectionMessage. A zero Color is the
// theme's text colour; Gap is space above the line, in pixels.
type MessageLine struct {
	Text  string
	Size  MessageSize
	Color sdl.Color
	Gap   int32
}

func (size MessageSize) font() *ttf.Font {
	switch size {
	case MessageSizeLarge:
		return internal.Fonts.LargeFont
	case MessageSizeSmall:
		return internal.Fonts.SmallFont
	}
	return internal.Fonts.MediumFont
}

// smaller is the size a line steps down to when the lines don't fit.
func (size MessageSize) smaller() MessageSize {
	switch size {
	case MessageSizeLarge:
		return MessageSizeMedium
	}
	return MessageSizeSmall
}

// The card's buttons and the space around them, in pixels.
const (
	cardSpacing       = 24
	cardButtonPadding = 80
	cardButtonInset   = 24
	cardButtonRing    = 3
	cardLineGap       = 8
	cardMargin        = 20 // above the lines and below the buttons
)

// selectionCard is a SelectionMessage drawn as a card: a title with a note
// at its right, styled lines, and the options side by side as buttons,
// the lines and buttons centred between the title and the footer.
type selectionCard struct {
	screen *SelectionScreen
	lines  []MessageLine
	texts  []*ui.Text
	rect   sdl.FRect
	top    float32
}

func newSelectionCard(s *SelectionScreen, message string, settings SelectionMessageSettings) *selectionCard {
	lines := settings.Lines
	if len(lines) == 0 {
		lines = []MessageLine{{Text: message, Size: MessageSizeLarge}}
	}
	return &selectionCard{screen: s, lines: lines}
}

// fit sets the texts for the lines at their sizes, stepping every line
// down a size, then another, while they are taller than room.
func (c *selectionCard) fit(width, room float32) float32 {
	sizes := make([]MessageSize, len(c.lines))
	for i, line := range c.lines {
		sizes[i] = line.Size
	}
	var height float32
	for step := 0; ; step++ {
		c.texts = c.texts[:0]
		height = 0
		for i, line := range c.lines {
			color := line.Color
			if color == (sdl.Color{}) {
				color = internal.GetTheme().TextColor
			}
			t := ui.NewText(line.Text, sizes[i].font(), color)
			t.MaxWidth = width
			c.texts = append(c.texts, t)
			height += float32(line.Gap) + t.Measure(ui.Constraints{MaxW: width, MaxH: ui.Unbounded}).H + c.lineGap()
		}
		if height <= room || step == 2 {
			return height
		}
		for i := range sizes {
			sizes[i] = sizes[i].smaller()
		}
	}
}

func (c *selectionCard) lineGap() float32 { return cardLineGap }

func buttonFont() *ttf.Font { return internal.Fonts.MediumFont }

func (c *selectionCard) buttonHeight() float32 {
	return float32(buttonFont().Height()) + cardButtonInset
}

// buttonWidth is every button's width: the widest option's, padded.
func (c *selectionCard) buttonWidth() float32 {
	var widest float32
	for _, o := range c.screen.options {
		if w, _, err := buttonFont().SizeUTF8(o.DisplayName); err == nil {
			widest = max(widest, float32(w))
		}
	}
	return widest + cardButtonPadding
}

func (c *selectionCard) Measure(ct ui.Constraints) ui.Size {
	return ui.Size{W: ct.MaxW, H: ct.MaxH}
}

func (c *selectionCard) Layout(r sdl.FRect) {
	c.rect = roundRect(r)
	t := ui.T()
	width := min(c.rect.W-2*t.ScreenMargin, t.BarMaxWidth)
	spacing := float32(cardSpacing)
	room := c.rect.H - 2*cardMargin - spacing - c.buttonHeight()
	height := c.fit(width, room)
	y := c.rect.Y + cardMargin + round32(max(room-height, 0)/2)
	x := c.rect.X + round32((c.rect.W-width)/2)
	for i, text := range c.texts {
		y += float32(c.lines[i].Gap)
		h := text.Measure(ui.Constraints{MaxW: width, MaxH: ui.Unbounded}).H
		text.Layout(sdl.FRect{X: x, Y: y, W: width, H: h})
		y += h + c.lineGap()
	}
	c.top = y + spacing
}

func (c *selectionCard) Update(dt time.Duration) {}

func (c *selectionCard) Draw(d *ui.Drawer) {
	for _, t := range c.texts {
		t.Draw(d)
	}
	c.drawButtons(d)
}

// drawButtons draws the options side by side, of one width, the selected
// one filled with the highlight colour and the others outlined.
func (c *selectionCard) drawButtons(d *ui.Drawer) {
	s := c.screen
	theme := internal.GetTheme()
	renderer := internal.RendererOf(d)
	w, h := c.buttonWidth(), c.buttonHeight()
	gap := float32(cardSpacing)
	n := float32(len(s.options))
	x := c.rect.X + round32((c.rect.W-(n*w+(n-1)*gap))/2)
	ring := float32(cardButtonRing)
	for i, o := range s.options {
		rect := sdl.FRect{X: x, Y: c.top, W: w, H: h}
		textColor := theme.TextColor
		if i == s.carousel.selected {
			internal.FillRounded(d, rect, h/2, theme.HighlightColor)
			textColor = theme.HighlightedTextColor
		} else {
			edge := theme.TextColor
			edge.A = 110
			internal.FillRounded(d, rect, h/2, edge)
			inner := sdl.FRect{X: rect.X + ring, Y: rect.Y + ring, W: rect.W - 2*ring, H: rect.H - 2*ring}
			internal.FillRounded(d, inner, inner.H/2, s.background.color)
		}
		if tex, tw, th := internal.RenderTextCached(renderer, buttonFont(), o.DisplayName, textColor); tex != nil {
			d.Copy(tex, nil, sdl.FRect{X: rect.X + round32((w-float32(tw))/2), Y: rect.Y + round32((h-float32(th))/2), W: float32(tw), H: float32(th)})
		}
		x += w + gap
	}
}

// cardTitle is the card's title at the left with its note at the right.
type cardTitle struct {
	title, note *ui.Label
	rect        sdl.FRect
}

func newCardTitle(title, note string) *cardTitle {
	theme := internal.GetTheme()
	t := ui.NewLabel(title, internal.Fonts.LargeFont, theme.TextColor)
	n := ui.NewLabel(note, internal.Fonts.SmallFont, theme.TextColor)
	n.Align = constants.TextAlignRight
	return &cardTitle{title: t, note: n}
}

func (c *cardTitle) Measure(ct ui.Constraints) ui.Size {
	if c.title.Text == "" {
		return ui.Size{}
	}
	return ui.Size{W: ct.MaxW, H: float32(c.title.Font.Height())}
}

func (c *cardTitle) Layout(r sdl.FRect) {
	c.rect = roundRect(r)
	if c.title.Text == "" {
		return
	}
	pad := ui.T().TextPaddingX
	noteW := c.note.Measure(ui.Constraints{MaxW: c.rect.W / 3, MaxH: c.rect.H}).W
	noteH := float32(c.note.Font.Height())
	c.note.Layout(sdl.FRect{X: c.rect.X + c.rect.W - pad - noteW, Y: c.rect.Y + round32((c.rect.H-noteH)/2), W: noteW, H: noteH})
	c.title.Layout(sdl.FRect{X: c.rect.X + pad, Y: c.rect.Y, W: max(c.rect.W-2*pad-noteW-ui.T().SpaceM, 0), H: c.rect.H})
}

func (c *cardTitle) Update(dt time.Duration) {
	c.title.Update(dt)
	c.note.Update(dt)
}

func (c *cardTitle) Draw(d *ui.Drawer) {
	if c.title.Text == "" {
		return
	}
	c.title.Draw(d)
	c.note.Draw(d)
}

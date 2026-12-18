package ui

import (
	"math"
	"strings"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"
)

const listFitCacheLimit = 256

type List struct {
	State           *ListState
	Font            *ttf.Font
	SecondaryFont   *ttf.Font // A row's Detail and Subtitle; Font when nil
	ItemSpacing     float32
	InputDelay      time.Duration
	EmptyMessage    string
	EmptyColor      sdl.Color
	Scroll          bool
	MarqueeSpeed    float32
	MarqueePause    time.Duration
	MaxPillFraction float32

	onSelect  func(i int, item *MenuItem)
	now       func() time.Time
	lastInput time.Time

	rect      sdl.FRect
	laidOut   bool
	snapNext  bool
	repeatHop bool
	seenJump  uint64
	offset    float32
	pillY     float32
	pillW     float32
	marquee   Marquee
	marqueeOn int
	marqueeT  string
	marqueeW  float32

	fit    fitCache
	subFit fitCache
}

func NewList(state *ListState, font *ttf.Font) *List {
	return &List{
		State:           state,
		Font:            font,
		SecondaryFont:   internal.Fonts.TinyFont,
		InputDelay:      constants.DefaultInputDelay,
		EmptyColor:      sdl.Color{R: 255, G: 255, B: 255, A: 255},
		Scroll:          true,
		MaxPillFraction: 1,
		marqueeOn:       -1,
	}
}

// Snap moves the pill and scroll to the cursor on the next update instead
// of sliding there, for a list whose rows were replaced.
func (l *List) Snap() {
	l.snapNext = true
}

func (l *List) OnSelect(fn func(i int, item *MenuItem)) {
	l.onSelect = fn
}

func (l *List) RowPitch() float32 {
	return l.rowHeight() + px(l.ItemSpacing)
}

// subtitled is whether any row has a second line, which makes every row
// taller so the rows stay even.
func (l *List) subtitled() bool {
	for i := range l.State.Items {
		if l.State.Items[i].Subtitle != "" {
			return true
		}
	}
	return false
}

func (l *List) secondaryFont() *ttf.Font {
	if l.SecondaryFont != nil {
		return l.SecondaryFont
	}
	return l.Font
}

func (l *List) subtitleHeight() float32 {
	if f := l.secondaryFont(); f != nil {
		return float32(f.Height())
	}
	return 0
}

// rowHeight is a row's height: a pill, taller by a line when rows have
// second lines.
func (l *List) rowHeight() float32 {
	if l.subtitled() {
		return T().RowHeight + l.subtitleHeight()
	}
	return T().RowHeight
}

// lineHeight is the height of a subtitled row's first line, which its
// text and detail are centred on.
func (l *List) lineHeight() float32 {
	return T().RowHeight
}

// fullWidth is whether a row's pill spans the list: a row with more than
// its name reads across the screen.
func (l *List) fullWidth(item MenuItem) bool {
	return item.Detail != "" || l.subtitled()
}

func (l *List) pillRadius() float32 {
	if l.subtitled() {
		return px(T().PillRadius * 2 / 3)
	}
	return T().PillRadius
}

func (l *List) pillRect() sdl.FRect {
	if len(l.State.Items) == 0 {
		return sdl.FRect{}
	}
	return sdl.FRect{X: l.rect.X, Y: l.rect.Y + px(l.pillY) - l.drawOffset(), W: px(l.pillW), H: l.rowHeight()}
}

func (l *List) scrollOffset() float32 {
	return l.offset
}

func (l *List) drawOffset() float32 {
	return px(l.offset)
}

func (l *List) RowTop(i int) float32 {
	return l.rowTop(i)
}

func (l *List) rowTop(i int) float32 {
	return l.rect.Y + float32(i)*l.RowPitch() - l.drawOffset()
}

// rowTextRect places text on a row: centred in it, or on the first line
// of a row with a second line, nudged down over it.
func (l *List) rowTextRect(item MenuItem, x, top float32, w, h int32) sdl.FRect {
	lineH := l.rowHeight()
	if item.Subtitle != "" {
		lineH = l.lineHeight()
		top += px(T().SpaceXS)
	}
	return sdl.FRect{X: px(x), Y: top + px((lineH-float32(h))/2), W: float32(w), H: float32(h)}
}

func (l *List) maxPillW() float32 {
	return px(l.rect.W * l.MaxPillFraction)
}

func (l *List) maxTextW() float32 {
	t := T()
	return max(0, l.maxPillW()-t.TextPaddingX-t.PillPaddingX)
}

func (l *List) Measure(c Constraints) Size {
	w := c.MaxW
	if w == Unbounded {
		w = 0
	}
	h := float32(len(l.State.Items)) * l.RowPitch()
	if c.MaxH != Unbounded {
		h = min(h, c.MaxH)
	}
	return Size{W: w, H: h}
}

func (l *List) Layout(r sdl.FRect) {
	r = snapRect(r)
	pages := int(math.Floor(float64(r.H / l.RowPitch())))
	if pages < 1 {
		pages = 1
	}
	l.State.SetPageSize(pages)
	if !l.laidOut || r.Y != l.rect.Y || r.H != l.rect.H {
		l.snapNext = true
	}
	l.laidOut = true
	l.rect = r
}

func (l *List) HandleInput(ev Event) bool {
	if !ev.Pressed {
		return false
	}
	page := max(l.State.PageSize, 1)
	var delta int
	switch ev.Button {
	case constants.VirtualButtonUp:
		delta = -1
	case constants.VirtualButtonDown:
		delta = 1
	case constants.VirtualButtonLeft:
		delta = -page
	case constants.VirtualButtonRight:
		delta = page
	default:
		return false
	}
	if len(l.State.Items) == 0 {
		return true
	}
	if !ev.Repeat {
		if l.now == nil {
			l.now = time.Now
		}
		now := l.now()
		if !l.lastInput.IsZero() && now.Sub(l.lastInput) < l.InputDelay {
			return true
		}
		l.lastInput = now
	}
	before := l.State.Selected
	beforeStart := l.State.VisibleStart
	if l.State.Reorder {
		l.State.MoveItem(delta)
	} else {
		l.State.MoveSelection(delta)
	}
	if ev.Repeat && l.State.VisibleStart != beforeStart {
		l.repeatHop = true
	}
	if l.State.Selected != before && l.onSelect != nil {
		l.onSelect(l.State.Selected, &l.State.Items[l.State.Selected])
	}
	return true
}

func (l *List) Update(dt time.Duration) {
	s := l.State
	if len(s.Items) == 0 {
		l.snapNext = true
		l.seenJump = s.jumpSeq
		l.offset, l.pillY, l.pillW = 0, 0, 0
		l.marqueeOn = -1
		return
	}
	s.Clamp()
	t := T()
	pitch := l.RowPitch()
	row := s.Selected - s.VisibleStart
	targetOffset := float32(s.VisibleStart) * pitch
	targetY := float32(s.Selected) * pitch
	text := s.RowText(s.Selected)
	textW, _ := sizeText(l.Font, text)
	targetW := min(l.maxPillW(), textW+2*t.PillPaddingX)
	if l.fullWidth(s.Items[s.Selected]) {
		targetW = l.maxPillW()
	}

	snap := l.snapNext || row < 0 || row >= s.PageSize
	if s.jumpSeq != l.seenJump {
		l.seenJump = s.jumpSeq
		if s.LastJump() == JumpFar {
			snap = true
		}
	}
	l.snapNext = false
	hop := l.repeatHop
	l.repeatHop = false

	if snap {
		l.offset, l.pillY, l.pillW = targetOffset, targetY, targetW
	} else {
		l.offset = Follow(l.offset, targetOffset, t.FollowHalfLife, dt)
		l.pillY = Follow(l.pillY, targetY, t.FollowHalfLife, dt)
		l.pillW = Follow(l.pillW, targetW, t.FollowHalfLife, dt)
		if hop {
			l.offset, l.pillY = targetOffset, targetY
		}
		if targetY < l.offset || targetY+l.rowHeight() > l.offset+l.rect.H {
			l.pillY = targetY
		}
	}

	boxW := l.maxTextW()
	if s.Selected != l.marqueeOn || text != l.marqueeT || boxW != l.marqueeW {
		l.marqueeOn = s.Selected
		l.marqueeT = text
		l.marqueeW = boxW
		l.marquee.Reset(textW, boxW)
	}
	if !l.Scroll {
		l.marquee.Update(dt, 0, 0)
		return
	}
	speed, pause := marqueeTiming(l.MarqueeSpeed, l.MarqueePause)
	l.marquee.Update(dt, speed, pause)
}

func (l *List) focusedText(text string, boxW float32) (string, bool) {
	if !l.Scroll || !l.marquee.Active() {
		return l.fitText(text, boxW), false
	}
	return text, true
}

func (l *List) fitText(text string, w float32) string {
	return l.fit.get(l.Font, text, w)
}

// fitCache keeps texts cut to a width in a font, so rows aren't measured
// again every frame.
type fitCache struct {
	m    map[string]string
	w    float32
	font *ttf.Font
}

func (c *fitCache) get(font *ttf.Font, text string, w float32) string {
	if c.m == nil || c.w != w || c.font != font || len(c.m) > listFitCacheLimit {
		c.m = make(map[string]string)
		c.w = w
		c.font = font
	}
	if s, ok := c.m[text]; ok {
		return s
	}
	s := internal.Ellipsize(text, int32(w), func(s string) int32 {
		tw, _ := sizeText(font, s)
		return int32(tw)
	})
	c.m[text] = s
	return s
}

func (l *List) Draw(d *Drawer) {
	if l.Font == nil || l.rect.W <= 0 || l.rect.H <= 0 {
		return
	}
	if len(l.State.Items) == 0 {
		d.PushClip(l.rect)
		l.drawEmpty(d)
		d.PopClip()
		return
	}
	clip := l.rect
	clip.H = min(clip.H, float32(max(l.State.PageSize, 1))*l.RowPitch())
	d.PushClip(clip)
	l.drawRows(d)
	d.PopClip()
}

func (l *List) drawRows(d *Drawer) {
	s := l.State
	t := T()
	theme := internal.GetTheme()
	renderer := internal.RendererOf(d)
	pitch := l.RowPitch()

	if pill := l.pillRect(); pill.W > 0 {
		fillRounded(d, pill, l.pillRadius(), theme.HighlightColor)
	}

	textX := l.rect.X + t.TextPaddingX
	bottom := l.rect.Y + l.rect.H
	for i := max(0, int(math.Floor(float64(l.drawOffset()/pitch)))); i < len(s.Items); i++ {
		y := l.rowTop(i)
		if y >= bottom {
			break
		}
		item := s.Items[i]
		focused := i == s.Selected
		textW := l.maxTextW()
		if item.Detail != "" {
			textW -= l.drawDetail(d, renderer, item, focused, y)
		}
		if item.Subtitle != "" {
			l.drawSubtitle(d, renderer, item.Subtitle, focused, textX, y)
		}
		text := s.RowText(i)
		if focused {
			l.drawFocused(d, renderer, item, text, theme.HighlightedTextColor, textX, y, textW)
			continue
		}
		tex, w, h := internal.RenderTextCached(renderer, l.Font, l.fitText(text, textW), theme.TextColor)
		if tex == nil {
			continue
		}
		d.Copy(tex, nil, l.rowTextRect(item, textX, y, w, h))
	}
}

// secondaryColor is a row's detail and second line: the theme's text
// colour, muted, or the highlighted text's colour, softened, on the pill.
func secondaryColor(focused bool) sdl.Color {
	if focused {
		c := internal.GetTheme().HighlightedTextColor
		c.A = 170
		return c
	}
	c := internal.GetTheme().TextColor
	c.A = 150
	return c
}

// drawDetail draws a row's detail at the right edge of the widest pill,
// centred on its first line, and returns the width it takes from the
// row's text.
func (l *List) drawDetail(d *Drawer, renderer *sdl.Renderer, item MenuItem, focused bool, top float32) float32 {
	tex, w, h := internal.RenderTextCached(renderer, l.secondaryFont(), item.Detail, secondaryColor(focused))
	if tex == nil {
		return 0
	}
	pad := T().TextPaddingX
	r := l.rowTextRect(item, l.rect.X+l.maxPillW()-pad-float32(w), top, w, h)
	d.Copy(tex, nil, r)
	return float32(w) + pad
}

// drawSubtitle draws a row's second line under its first, cut to fit.
func (l *List) drawSubtitle(d *Drawer, renderer *sdl.Renderer, subtitle string, focused bool, x, top float32) {
	font := l.secondaryFont()
	text := l.subFit.get(font, subtitle, l.maxTextW())
	tex, w, h := internal.RenderTextCached(renderer, font, text, secondaryColor(focused))
	if tex == nil {
		return
	}
	y := top + px(l.lineHeight()-T().SpaceS)
	d.Copy(tex, nil, sdl.FRect{X: px(x), Y: y, W: float32(w), H: float32(h)})
}

func (l *List) drawFocused(d *Drawer, renderer *sdl.Renderer, item MenuItem, text string, color sdl.Color, x, y, boxW float32) {
	rowH := l.rowHeight()
	shown, scrolling := l.focusedText(text, boxW)
	if !scrolling {
		tex, w, h := internal.RenderTextCached(renderer, l.Font, shown, color)
		if tex != nil {
			d.Copy(tex, nil, l.rowTextRect(item, x, y, w, h))
		}
		return
	}
	tex, w, h := internal.RenderTextCached(renderer, l.Font, shown, color)
	if tex == nil {
		return
	}
	d.PushClip(sdl.FRect{X: x, Y: y, W: boxW, H: rowH})
	d.Copy(tex, nil, l.rowTextRect(item, x-px(l.marquee.Offset()), y, w, h))
	d.PopClip()
}

func (l *List) drawEmpty(d *Drawer) {
	if l.EmptyMessage == "" {
		return
	}
	renderer := internal.RendererOf(d)
	normalized := strings.ReplaceAll(strings.ReplaceAll(l.EmptyMessage, "\r\n", "\n"), "\r", "\n")
	lines := strings.Split(normalized, "\n")
	lineH := float32(l.Font.Height())
	top := l.rect.Y + px((l.rect.H-float32(len(lines))*lineH)/2)
	for i, line := range lines {
		if line == "" {
			continue
		}
		tex, w, h := internal.RenderTextCached(renderer, l.Font, line, l.EmptyColor)
		if tex == nil {
			continue
		}
		d.Copy(tex, nil, sdl.FRect{
			X: l.rect.X + px((l.rect.W-float32(w))/2),
			Y: top + float32(i)*lineH + px((lineH-float32(h))/2),
			W: float32(w),
			H: float32(h),
		})
	}
}

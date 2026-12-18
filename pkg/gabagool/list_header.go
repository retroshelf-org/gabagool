package gabagool

import (
	"fmt"
	"image/color"
	"math"
	"time"
	"unsafe"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"
)

// ListHeader is a status block drawn under a list's title and above its
// items: an optional icon in a filled circle, a title line and smaller lines
// below it, on an optional panel. Items start below it.
type ListHeader struct {
	Icon            string    // A glyph drawn in the circle; no circle when empty and not Spinning
	Spinning        bool      // Draws a turning ring in the circle instead of Icon, for work in progress
	IconColor       sdl.Color // The circle's fill
	IconTextColor   sdl.Color // The glyph's colour; the theme's button label colour when unset
	Title           string
	Lines           []string  // Each wraps to the panel's width
	BackgroundColor sdl.Color // The panel's fill; no panel when its alpha is 0
}

// spinnerTurn is how long the ring takes to go round once.
const spinnerTurn = 900 * time.Millisecond

// spinnerTextures keeps the rings drawn, by size and colour.
var spinnerTextures = internal.NewTextureCacheWithSize(4)

func mutedTextColor() sdl.Color {
	c := internal.GetTheme().TextColor
	c.A = 150
	return c
}

// listHeaderView draws a ListHeader across the width it is laid out at.
type listHeaderView struct {
	header *ListHeader
	lines  []*ui.Text
	rect   sdl.FRect
	now    func() time.Time
}

func newListHeaderView() *listHeaderView {
	return &listHeaderView{now: time.Now}
}

// show sets the header drawn; nil draws nothing and takes no room.
func (v *listHeaderView) show(h *ListHeader) {
	if h == v.header {
		return
	}
	v.header = h
	v.lines = nil
	if h == nil {
		return
	}
	for _, line := range h.Lines {
		t := ui.NewText(line, linesFont(), mutedTextColor())
		t.Align = constants.TextAlignLeft
		v.lines = append(v.lines, t)
	}
}

func titleFont() *ttf.Font { return internal.Fonts.MediumFont }

func linesFont() *ttf.Font {
	if internal.Fonts.TinyFont != nil {
		return internal.Fonts.TinyFont
	}
	return internal.Fonts.SmallFont
}

type headerLayout struct {
	padding, iconSize, gap, lineGap, textW, textH, height float32
}

func (v *listHeaderView) layout(width float32) headerLayout {
	t := ui.T()
	l := headerLayout{padding: t.SpaceM + t.SpaceXS, gap: t.SpaceM + t.SpaceXS, lineGap: t.SpaceXS}
	if v.header.Icon != "" || v.header.Spinning {
		l.iconSize = float32(math.Round(float64(titleFont().Height()) * 1.8))
	}
	l.textW = width - 2*l.padding
	if l.iconSize > 0 {
		l.textW -= l.iconSize + l.gap
	}
	l.textW = max(l.textW, 0)
	l.textH = float32(titleFont().Height())
	for _, t := range v.lines {
		l.textH += l.lineGap + t.Measure(ui.Constraints{MaxW: l.textW, MaxH: ui.Unbounded}).H
	}
	l.height = max(l.iconSize, l.textH) + 2*l.padding
	return l
}

func (v *listHeaderView) Measure(c ui.Constraints) ui.Size {
	if v.header == nil {
		return ui.Size{}
	}
	return ui.Size{W: c.MaxW, H: v.layout(c.MaxW).height}
}

func (v *listHeaderView) Layout(r sdl.FRect) {
	v.rect = roundRect(r)
	if v.header == nil {
		return
	}
	l := v.layout(v.rect.W)
	textX := v.rect.X + l.padding
	if l.iconSize > 0 {
		textX += l.iconSize + l.gap
	}
	y := v.rect.Y + l.padding + round32((l.height-2*l.padding-l.textH)/2) + float32(titleFont().Height())
	for _, t := range v.lines {
		y += l.lineGap
		h := t.Measure(ui.Constraints{MaxW: l.textW, MaxH: ui.Unbounded}).H
		t.Layout(sdl.FRect{X: textX, Y: y, W: l.textW, H: h})
		y += h
	}
}

func (v *listHeaderView) Update(dt time.Duration) {}

func (v *listHeaderView) Draw(d *ui.Drawer) {
	h := v.header
	if h == nil {
		return
	}
	renderer := internal.RendererOf(d)
	l := v.layout(v.rect.W)
	if h.BackgroundColor.A > 0 {
		internal.FillRounded(d, v.rect, ui.T().SpaceM, h.BackgroundColor)
	}
	textX := v.rect.X + l.padding
	if l.iconSize > 0 {
		icon := sdl.FRect{X: textX, Y: v.rect.Y + round32((l.height-l.iconSize)/2), W: l.iconSize, H: l.iconSize}
		internal.FillRounded(d, icon, l.iconSize/2, h.IconColor)
		glyph := h.IconTextColor
		if glyph.A == 0 {
			glyph = internal.GetTheme().ButtonLabelColor
		}
		if h.Spinning {
			v.drawSpinner(renderer, glyph, icon)
		} else if tex, w, th := internal.RenderTextCached(renderer, titleFont(), h.Icon, glyph); tex != nil {
			d.Copy(tex, nil, sdl.FRect{X: icon.X + round32((icon.W-float32(w))/2), Y: icon.Y + round32((icon.H-float32(th))/2), W: float32(w), H: float32(th)})
		}
		textX += l.iconSize + l.gap
	}
	top := v.rect.Y + l.padding + round32((l.height-2*l.padding-l.textH)/2)
	if tex, w, th := internal.RenderTextCached(renderer, titleFont(), h.Title, internal.GetTheme().TextColor); tex != nil {
		// A title wider than the panel is clipped, not squeezed.
		w = min(w, int32(l.textW))
		d.Copy(tex, &sdl.Rect{W: w, H: th}, sdl.FRect{X: textX, Y: top, W: float32(w), H: float32(th)})
	}
	for _, t := range v.lines {
		t.Draw(d)
	}
}

// drawSpinner draws the ring in the icon, turned by the clock, so it keeps
// moving as the list redraws each frame.
func (v *listHeaderView) drawSpinner(renderer *sdl.Renderer, c sdl.Color, icon sdl.FRect) {
	size := int32(icon.W * 52 / 100)
	key := fmt.Sprintf("%d:%d,%d,%d,%d", size, c.R, c.G, c.B, c.A)
	tex := spinnerTextures.Get(key)
	if tex == nil {
		tex = spinnerTexture(renderer, size, c)
		if tex == nil {
			return
		}
		spinnerTextures.Set(key, tex)
	}
	angle := float64(v.now().UnixNano()%int64(spinnerTurn)) / float64(spinnerTurn) * 360
	dst := sdl.Rect{X: int32(icon.X+icon.W/2) - size/2, Y: int32(icon.Y+icon.H/2) - size/2, W: size, H: size}
	_ = renderer.CopyEx(tex, nil, &dst, angle, &sdl.Point{X: size / 2, Y: size / 2}, sdl.FLIP_NONE)
}

func spinnerTexture(renderer *sdl.Renderer, size int32, c sdl.Color) *sdl.Texture {
	if size <= 0 {
		return nil
	}
	img := internal.SpinnerImage(int(size), color.NRGBA{R: c.R, G: c.G, B: c.B, A: c.A})
	surface, err := sdl.CreateRGBSurfaceWithFormatFrom(unsafe.Pointer(&img.Pix[0]), size, size, 32, int32(img.Stride), uint32(sdl.PIXELFORMAT_ABGR8888))
	if err != nil {
		return nil
	}
	defer surface.Free()
	tex, err := renderer.CreateTextureFromSurface(surface)
	if err != nil {
		return nil
	}
	_ = tex.SetBlendMode(sdl.BLENDMODE_BLEND)
	return tex
}

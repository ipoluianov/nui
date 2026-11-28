package ui

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/ipoluianov/nui/internal/platforms"
)

// The backgrounds under an opaque child (and the window's under the top
// widget) are not painted; the frame is the same as with them painted, at
// any scale, for children covering their parent or not, scrolled,
// translucent or hidden
func TestCoveredBackgroundsSameFrame(t *testing.T) {
	layouts := map[string]func(f *Form){
		"table": func(f *Form) {
			f.Panel().SetPanelPadding(0)
			tb := NewTable()
			tb.SetColumnCount(3)
			tb.SetRowCount(40)
			for r := range 40 {
				tb.SetCellText2(r, 1, fmt.Sprint("cell ", r))
			}
			f.Panel().AddWidget(0, 0, tb)
		},
		"nested": func(f *Form) {
			f.Panel().SetPanelPadding(0)
			outer := NewPanel()
			outer.SetPanelPadding(0)
			outer.SetAutoFillBackground(true)
			outer.SetBackgroundColor(color.RGBA{200, 30, 30, 255})
			inner := NewPanel()
			inner.SetAutoFillBackground(true)
			inner.SetBackgroundColor(color.RGBA{30, 200, 30, 255})
			inner.AddWidget(0, 0, NewLabel("inner"))
			outer.AddWidget(0, 0, inner)
			f.Panel().AddWidget(0, 0, outer)
		},
		"translucent": func(f *Form) {
			p := NewPanel()
			p.SetAutoFillBackground(true)
			p.SetBackgroundColor(color.RGBA{0, 0, 200, 100})
			p.AddWidget(0, 0, NewButton("b"))
			f.Panel().AddWidget(0, 0, p)
		},
		"hidden": func(f *Form) {
			p := NewPanel()
			p.SetAutoFillBackground(true)
			p.SetBackgroundColor(color.RGBA{0, 200, 200, 255})
			f.Panel().AddWidget(0, 0, p)
			f.Panel().AddWidget(0, 1, NewLabel("label"))
			p.SetVisible(false)
		},
		"scrolled": func(f *Form) {
			lv := NewListView()
			var items []string
			for i := range 200 {
				items = append(items, fmt.Sprint("item ", i))
			}
			lv.SetItems(items)
			f.Panel().AddWidget(0, 0, lv)
			lv.SetCurrentRow(150)
		},
	}
	for name, build := range layouts {
		f := NewForm()
		f.SetSize(300, 200)
		build(f)
		f.Show()
		platforms.RunHeadlessPosted()
		for _, scale := range []float64{1, 1.5, 2, 3} {
			paint := func(all bool) []byte {
				paintCoveredBackgrounds = all
				defer func() { paintCoveredBackgrounds = false }()
				rgba := image.NewRGBA(image.Rect(0, 0, int(300*scale), int(200*scale)))
				for i := range rgba.Pix {
					rgba.Pix[i] = uint8(i * 7) // what was there: all of it painted over
				}
				f.repaint.all = true
				f.paintFrame(rgba, scale)
				return rgba.Pix
			}
			if !bytes.Equal(paint(false), paint(true)) {
				t.Errorf("%s at %v: the frame differs", name, scale)
			}
		}
		f.Close()
	}
}

// themeBackgroundOpaque agrees with the theme's backgrounds at every
// elevation, for opaque and translucent palettes
func TestThemeBackgroundOpaque(t *testing.T) {
	for _, base := range []ThemePalette{LightPalette, DarkPalette} {
		for _, see := range []int{-1, 0, 1, 2, 3, 4, 5} {
			p := base
			cols := []*color.RGBA{&p.Highlight, &p.HighlightedText, &p.Base, &p.Text, &p.Window, &p.WindowText, &p.PopupBase}
			if see >= 0 && see < len(cols) {
				cols[see].A = 200
			}
			for _, role := range []string{"", "surface", "base", "popup", "primary", "secondary"} {
				all := true
				for e := -4; e <= 15; e++ {
					if themeBackground(&p, e, role).A != 255 {
						all = false
					}
				}
				if got := themeBackgroundOpaque(&p, role); got && !all {
					t.Errorf("palette %d translucent, role %q: reported opaque", see, role)
				}
			}
		}
	}
}

package ui

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"math/rand"
	"testing"
)

// fillRectF draws what its plain version (refFillRectF, as it was before the
// rows between the edge rows were blended at once) draws, to the bit
func TestFillRectFMatchesReference(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for n := 0; n < 50000; n++ {
		a := image.NewRGBA(image.Rect(0, 0, 24, 24))
		for i := range a.Pix {
			a.Pix[i] = uint8(rng.Intn(256))
			if i%4 == 3 && rng.Intn(3) > 0 {
				a.Pix[i] = 255
			}
		}
		b := image.NewRGBA(a.Rect)
		copy(b.Pix, a.Pix)
		ca, cb := NewCanvasScaled(a, 1), NewCanvasScaled(b, 1)
		ca.SetDirectTranslateAndClip(1, 2, 20, 19)
		cb.SetDirectTranslateAndClip(1, 2, 20, 19)
		x, y := rng.Float64()*30-4, rng.Float64()*30-4
		w, h := rng.Float64()*6, rng.Float64()*20
		switch rng.Intn(4) {
		case 0:
			y, h = float64(rng.Intn(20)), float64(rng.Intn(5))
		case 1:
			x, w = float64(rng.Intn(20))+0.5, 1
		}
		col := color.RGBA{uint8(rng.Intn(256)), uint8(rng.Intn(256)), uint8(rng.Intn(256)), uint8(rng.Intn(256))}
		if rng.Intn(3) == 0 {
			col.A = 255
		}
		ca.fillRectF(x, y, w, h, col)
		refFillRectF(cb, x, y, w, h, col)
		if !bytes.Equal(a.Pix, b.Pix) {
			t.Fatalf("case %d (%v %v %v %v %v) differs", n, x, y, w, h, col)
		}
	}
}

// refFillRectF is fillRectF pixel by pixel through mixPixelAt
func refFillRectF(c *Canvas, x, y, w, h float64, col color.RGBA) {
	if w <= 0 || h <= 0 || col.A == 0 {
		return
	}
	s := c.scale
	x0 := float64(c.state.translateX) + x*s
	y0 := float64(c.state.translateY) + y*s
	x1, y1 := x0+w*s, y0+h*s
	clip := c.clipRect().Intersect(c.rgba.Rect)
	px0, px1 := int(math.Floor(x0)), int(math.Ceil(x1))
	py0, py1 := int(math.Floor(y0)), int(math.Ceil(y1))
	if px0 < clip.Min.X {
		px0 = clip.Min.X
	}
	if py0 < clip.Min.Y {
		py0 = clip.Min.Y
	}
	if px1 > clip.Max.X {
		px1 = clip.Max.X
	}
	if py1 > clip.Max.Y {
		py1 = clip.Max.Y
	}
	if px0 >= px1 || py0 >= py1 {
		return
	}
	// cover returns how much of the pixel p the span [lo, hi) takes
	cover := func(p int, lo, hi float64) float64 {
		a, b := float64(p), float64(p+1)
		if lo > a {
			a = lo
		}
		if hi < b {
			b = hi
		}
		if b <= a {
			return 0
		}
		return b - a
	}
	// The coverage of each column, the same in every row but the first
	// and the last: a line is a few columns wide
	var colBuf [8]float64
	cols := colBuf[:0]
	if px1-px0 > len(colBuf) {
		cols = make([]float64, 0, px1-px0)
	}
	for px := px0; px < px1; px++ {
		cols = append(cols, cover(px, x0, x1))
	}
	r, g, b := uint32(col.R), uint32(col.G), uint32(col.B)
	a := float64(col.A)
	var full [8]uint32
	fullA := full[:0]
	if len(cols) > len(full) {
		fullA = make([]uint32, 0, len(cols))
	}
	for _, cv := range cols {
		fullA = append(fullA, uint32(a*cv+0.5))
	}
	for py := py0; py < py1; py++ {
		off := c.rgba.PixOffset(px0, py)
		cy := 1.0
		if py == py0 || py == py1-1 {
			cy = cover(py, y0, y1)
		}
		for i, cv := range cols {
			alpha := fullA[i]
			if cy != 1 {
				alpha = uint32(a*cv*cy + 0.5)
			}
			if alpha != 0 {
				c.mixPixelAt(off, r, g, b, alpha)
			}
			off += 4
		}
	}
}

// chartColumns replays the columns of chart lines: 20 lines over 1280
// pixels, of the height tall (a noisy line) or short (a smooth one)
func chartColumns(b *testing.B, fill func(c *Canvas, x, y, w, h float64, col color.RGBA), tall bool) {
	img := image.NewRGBA(image.Rect(0, 0, 1280, 500))
	c := NewCanvasScaled(img, 1)
	c.SetDirectTranslateAndClip(0, 0, 1280, 500)
	rng := rand.New(rand.NewSource(2))
	type call struct{ x, y, h float64 }
	var calls []call
	for l := 0; l < 20; l++ {
		for i := 0; i < 1280; i++ {
			h := rng.Float64() * 4
			if tall {
				h = rng.Float64() * 150
			}
			calls = append(calls, call{float64(i) + 0.5*rng.Float64(), 50 + 400*rng.Float64(), h})
		}
	}
	col := color.RGBA{30, 100, 200, 255}
	for b.Loop() {
		for _, k := range calls {
			fill(c, k.x-0.5, k.y-0.5, 1, k.h+1, col)
		}
	}
}

func BenchmarkFillRectFColumnsShort(b *testing.B) {
	chartColumns(b, func(c *Canvas, x, y, w, h float64, col color.RGBA) { c.fillRectF(x, y, w, h, col) }, false)
}
func BenchmarkFillRectFColumnsTall(b *testing.B) {
	chartColumns(b, func(c *Canvas, x, y, w, h float64, col color.RGBA) { c.fillRectF(x, y, w, h, col) }, true)
}

// refFillRectPixels is fillRectPixels with blend8 on each byte
func refFillRectPixels(c *Canvas, x int, y int, width int, height int, colr color.Color) {

	if x < c.rgba.Rect.Min.X {
		width -= c.rgba.Rect.Min.X - x
		x = c.rgba.Rect.Min.X
	}

	if y < c.rgba.Rect.Min.Y {
		height -= c.rgba.Rect.Min.Y - y
		y = c.rgba.Rect.Min.Y
	}

	if x+width > c.rgba.Rect.Max.X {
		width = c.rgba.Rect.Max.X - x
	}

	if y+height > c.rgba.Rect.Max.Y {
		height = c.rgba.Rect.Max.Y - y
	}

	if width < 0 {
		return
	}

	if height < 0 {
		return
	}

	clip := c.clipRect()
	if x < clip.Min.X {
		width -= clip.Min.X - x
		x = clip.Min.X
	}

	if y < clip.Min.Y {
		height -= clip.Min.Y - y
		y = clip.Min.Y
	}

	if x+width > clip.Max.X {
		width = clip.Max.X - x
	}

	if y+height > clip.Max.Y {
		height = clip.Max.Y - y
	}

	if width < 1 {
		return
	}

	if height < 1 {
		return
	}

	if _, _, _, a := colr.RGBA(); a == 65535 {
		cc := color.RGBAModel.Convert(colr).(color.RGBA)
		// The first row filled by doubling its filled part, the others
		// copied from it: no pixel loop, nothing allocated
		first := c.rgba.PixOffset(x, y)
		line := c.rgba.Pix[first : first+width*4]
		line[0], line[1], line[2], line[3] = cc.R, cc.G, cc.B, cc.A
		for filled := 4; filled < len(line); filled *= 2 {
			copy(line[filled:], line[:filled])
		}
		for yy := y + 1; yy < y+height; yy++ {
			offset := c.rgba.PixOffset(x, yy)
			copy(c.rgba.Pix[offset:offset+width*4], line)
		}
	} else {
		// Blended as by MixPixel, pixel by pixel; the rectangle is within
		// the clip and the image already
		r, g, b, alpha := straightRGBA8(colr)
		if alpha == 0 {
			return
		}
		if c.state.linear {
			for yy := y; yy < y+height; yy++ {
				for xx := x; xx < x+width; xx++ {
					c.mixPixelAt(c.rgba.PixOffset(xx, yy), r, g, b, alpha)
				}
			}
			return
		}
		// blend8 with the source's part computed once
		sr, sg, sb, ia := r*alpha+128, g*alpha+128, b*alpha+128, 255-alpha
		for yy := y; yy < y+height; yy++ {
			offset := c.rgba.PixOffset(x, yy)
			row := c.rgba.Pix[offset : offset+width*4 : offset+width*4]
			for i := 0; i < len(row); i += 4 {
				px := row[i : i+4 : i+4]
				v := sr + uint32(px[0])*ia
				px[0] = uint8((v + v>>8) >> 8)
				v = sg + uint32(px[1])*ia
				px[1] = uint8((v + v>>8) >> 8)
				v = sb + uint32(px[2])*ia
				px[2] = uint8((v + v>>8) >> 8)
				if px[3] != 255 {
					px[3] = blend8(uint32(px[3]), 255, alpha)
				}
			}
		}
	}
}

// fillRectPixels blends a translucent color as its plain version
// (refFillRectPixels, a byte at a time) does, to the bit
func TestFillRectPixelsMatchesReference(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	for n := 0; n < 3000; n++ {
		a := image.NewRGBA(image.Rect(0, 0, 30, 20))
		rng.Read(a.Pix)
		for i := 3; i < len(a.Pix); i += 4 {
			if rng.Intn(3) > 0 {
				a.Pix[i] = 255
			}
		}
		b := image.NewRGBA(a.Rect)
		copy(b.Pix, a.Pix)
		ca, cb := NewCanvasScaled(a, 1), NewCanvasScaled(b, 1)
		col := color.RGBA{uint8(rng.Intn(256)), uint8(rng.Intn(256)), uint8(rng.Intn(256)), uint8(rng.Intn(256))}
		x, y, w, h := rng.Intn(40)-5, rng.Intn(30)-5, rng.Intn(40), rng.Intn(30)
		ca.fillRectPixels(x, y, w, h, col)
		refFillRectPixels(cb, x, y, w, h, col)
		if !bytes.Equal(a.Pix, b.Pix) {
			t.Fatalf("case %d differs", n)
		}
	}
}

func benchRect(b *testing.B, f func(c *Canvas)) {
	img := image.NewRGBA(image.Rect(0, 0, 300, 200))
	c := NewCanvasScaled(img, 1)
	c.SetDirectTranslateAndClip(0, 0, 300, 200)
	for b.Loop() {
		f(c)
	}
}
func BenchmarkFillRectPixelsTranslucent(b *testing.B) {
	benchRect(b, func(c *Canvas) { c.fillRectPixels(0, 0, 300, 200, color.RGBA{40, 80, 160, 100}) })
}

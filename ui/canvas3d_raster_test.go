package ui

import (
	"image"
	"image/color"
	"math"
	"math/rand"
	"testing"
)

// The span of a row keeps every sample inside the three edges
func TestEdgeSpanKeepsInside(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	val := func() float32 {
		switch rng.Intn(8) {
		case 0:
			return 0
		case 1:
			return float32(rng.Intn(5) - 2)
		}
		return float32(rng.NormFloat64() * 3)
	}
	for range 200_000 {
		x0 := int32(rng.Intn(20))
		x1 := x0 + int32(rng.Intn(40))
		r := [3]float32{val() * 10, val() * 10, val() * 10}
		e := [3]float32{val(), val(), val()}
		sp := newEdgeSpan(x0, x1, e[0], e[1], e[2])
		xs, xe, ok := sp.row(r[0], r[1], r[2])
		for x := x0; x <= x1; x++ {
			fx := float32(x)
			if r[0]+e[0]*fx < 0 || r[1]+e[1]*fx < 0 || r[2]+e[2]*fx < 0 {
				continue
			}
			if !ok || x < xs || x > xe {
				t.Fatalf("box %d..%d r %v e %v: %d inside, span %d..%d %v", x0, x1, r, e, x, xs, xe, ok)
			}
		}
		if ok && (xs < x0 || xe > x1) {
			t.Fatalf("box %d..%d: span %d..%d out of it", x0, x1, xs, xe)
		}
	}
}

// renderTestScene draws lit, translucent, textured surfaces with lines
func renderTestScene(aa, workers int, ortho bool) *image.RGBA {
	tex := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			a := uint8(255)
			if (x/4+y/4)%2 == 0 {
				a = 0
			}
			tex.Set(x, y, color.RGBA{uint8(x * 16), uint8(y * 16), 200, a})
		}
	}
	s := NewScene3D()
	s.Background = color.RGBA{30, 30, 40, 255}
	s.Lights = []Light{{Direction: V3(-1, -1, -1)}, {Kind: LightPoint, Position: V3(1, 2, 1)}}
	s.Add(NewSphereMesh(0.6, 32, 16), Material{Color: color.RGBA{60, 140, 230, 255}, Specular: 0.8})
	o := s.Add(NewBoxMesh(0.8, 0.8, 0.8), Material{Color: color.RGBA{200, 60, 60, 120}, EdgeColor: color.RGBA{0, 0, 0, 255}})
	o.Transform = Translate4(V3(0.9, 0, 0))
	p := s.Add(NewPlaneMesh(3, 3, 1, 1), Material{Color: color.RGBA{255, 255, 255, 255}, Texture: tex, DoubleSided: true})
	p.Transform = Translate4(V3(0, -0.7, 0))
	c := s.Add(NewCylinderMesh(0.3, 0.3, 1, 24, true), Material{Color: color.RGBA{80, 200, 90, 255}, Flat: true})
	c.Transform = Translate4(V3(-1, 0, 0.3))
	s.AddGrid(3, 0.5, color.RGBA{128, 128, 128, 255})
	cam := NewCamera(V3(1.5, 1.5, 2.5), V3(0, 0, 0))
	cam.Orthographic = ortho
	r := NewRenderer3D()
	r.Antialias = aa
	r.Workers = workers
	return r.RenderImage(197, 151, s, cam)
}

// A pixel is lit once with several samples: the bands of the workers are
// whole rows of pixels, so how many draw does not change the picture
func TestRender3DWorkersSamePicture(t *testing.T) {
	for _, aa := range []int{1, 2, 3, 4} {
		for _, ortho := range []bool{false, true} {
			one := renderTestScene(aa, 1, ortho)
			for _, w := range []int{2, 3, 7} {
				if got := renderTestScene(aa, w, ortho); string(got.Pix) != string(one.Pix) {
					t.Fatalf("antialias %d ortho %v: %d workers draw another picture than one", aa, ortho, w)
				}
			}
		}
	}
}

// The axes are seen over the lines of the grid they lie on, from every
// side, whichever was added first: of the lines that coincide, the wider
// one is in front. Each axis is drawn with the lines along it only: where a
// line crosses an axis, half of its width is nearer than the axis there.
func TestAxesOverGrid(t *testing.T) {
	gray := color.RGBA{128, 128, 128, 255}
	red, blue := color.RGBA{220, 50, 47, 255}, color.RGBA{38, 110, 220, 255}
	for _, aa := range []int{1, 2, 3} {
		for k := range 16 {
			ang := float64(k) * math.Pi / 8
			for _, ortho := range []bool{false, true} {
				for _, alongX := range []bool{true, false} {
					for _, gridFirst := range []bool{true, false} {
						render := func(grid bool) *image.RGBA {
							s := NewScene3D()
							s.Background = color.RGBA{255, 255, 255, 255}
							axis := func() {
								if alongX {
									s.AddLine(V3(0, 0, 0), V3(1.5, 0, 0), red, 2)
								} else {
									s.AddLine(V3(0, 0, 0), V3(0, 0, 1.5), blue, 2)
								}
							}
							if !gridFirst {
								axis()
							}
							for i := -4; grid && i <= 4; i++ {
								v := float64(i) / 2
								if alongX {
									s.AddLine(V3(-2, 0, v), V3(2, 0, v), gray, 1)
								} else {
									s.AddLine(V3(v, 0, -2), V3(v, 0, 2), gray, 1)
								}
							}
							if gridFirst {
								axis()
							}
							cam := NewCamera(V3(3*math.Cos(ang), 1.5, 3*math.Sin(ang)), V3(0, 0, 0))
							cam.Orthographic = ortho
							r := NewRenderer3D()
							r.Antialias = aa
							return r.RenderImage(240, 160, s, cam)
						}
						alone, over := render(false), render(true)
						seen, lost := 0, 0
						for i := 0; i < len(alone.Pix); i += 4 {
							// The pixels all of whose samples are of the axis
							p := alone.Pix[i : i+4]
							if p[0] != p[1] || p[1] != p[2] {
								if (color.RGBA{p[0], p[1], p[2], p[3]}) != red && (color.RGBA{p[0], p[1], p[2], p[3]}) != blue {
									continue
								}
								seen++
								if string(over.Pix[i:i+4]) != string(p) {
									lost++
								}
							}
						}
						if seen == 0 {
							t.Fatalf("aa %d angle %d ortho %v: no axis pixels", aa, k, ortho)
						}
						if lost > 0 {
							t.Errorf("aa %d angle %d ortho %v along x %v grid first %v: %d of %d pixels of the axis hidden by the grid",
								aa, k, ortho, alongX, gridFirst, lost, seen)
						}
					}
				}
			}
		}
	}
}

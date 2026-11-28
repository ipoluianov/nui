package ui

import (
	"image"
	"math/rand"
	"testing"
)

// The lanes give blend8 for every byte of the source, of the destination
// and every alpha, in every lane of a row of two pixels
func TestBlendLanesExact(t *testing.T) {
	for a := uint32(0); a < 256; a++ {
		for s := uint32(0); s < 256; s++ {
			k := newRowBlend(s, s, s, a)
			for d := uint32(0); d < 256; d++ {
				row := []byte{byte(d), byte(d), byte(d), byte(d), byte(255 - d), byte(255 - d), byte(255 - d), byte(255 - d)}
				k.over(row)
				for i, dst := range []uint32{d, 255 - d} {
					want := blend8(dst, s, a)
					if row[i*4] != want || row[i*4+1] != want || row[i*4+2] != want || row[i*4+3] != blend8(dst, 255, a) {
						t.Fatalf("d %d s %d a %d: %v", dst, s, a, row[i*4:i*4+4])
					}
				}
			}
		}
	}
	// An opaque pixel stays opaque, as the canvas keeps it
	for a := uint32(0); a < 256; a++ {
		if blend8(255, 255, a) != 255 {
			t.Fatalf("alpha %d", a)
		}
	}
}

// rowBlend gives blend8 on every byte, for rows of an odd number of pixels
// too
func TestRowBlendExact(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	for range 200_000 {
		n := rng.Intn(7)
		row := make([]byte, n*4)
		rng.Read(row)
		r, g, b, a := uint32(rng.Intn(256)), uint32(rng.Intn(256)), uint32(rng.Intn(256)), uint32(rng.Intn(256))
		want := make([]byte, len(row))
		for i := 0; i < len(row); i += 4 {
			want[i], want[i+1], want[i+2] = blend8(uint32(row[i]), r, a), blend8(uint32(row[i+1]), g, a), blend8(uint32(row[i+2]), b, a)
			want[i+3] = blend8(uint32(row[i+3]), 255, a)
		}
		newRowBlend(r, g, b, a).over(row)
		if string(row) != string(want) {
			t.Fatalf("%v, want %v", row, want)
		}
	}
}

// mixPixel gives blend8 on every byte, every alpha
func TestMixPixelExact(t *testing.T) {
	for k := uint32(0); k < 256; k++ {
		for s := uint32(0); s < 256; s++ {
			for d := uint32(0); d < 256; d++ {
				p := d | (255-d)<<8 | d<<16 | (d^0x5A)<<24
				got := mixPixel(p, s|(255-s)<<16, s|255<<16, k)
				want := uint32(blend8(d, s, k)) | uint32(blend8(255-d, s, k))<<8 | uint32(blend8(d, 255-s, k))<<16 | uint32(blend8(d^0x5A, 255, k))<<24
				if got != want {
					t.Fatalf("d %d s %d k %d: %08x, want %08x", d, s, k, got, want)
				}
			}
		}
	}
}

// rectMinus covers what is outside the cut, once, and nothing inside it
func TestRectMinus(t *testing.T) {
	rng := rand.New(rand.NewSource(4))
	for range 5000 {
		r := image.Rect(rng.Intn(20), rng.Intn(20), rng.Intn(20)+10, rng.Intn(20)+10)
		cut := image.Rect(rng.Intn(30)-5, rng.Intn(30)-5, rng.Intn(30)-5, rng.Intn(30)-5)
		out, n := rectMinus(r, cut)
		for y := -5; y < 35; y++ {
			for x := -5; x < 35; x++ {
				p := image.Pt(x, y)
				count := 0
				for _, q := range out[:n] {
					if p.In(q) {
						count++
					}
				}
				want := 0
				if p.In(r) && !p.In(cut.Canon()) {
					want = 1
				}
				if p.In(r) && cut.Empty() {
					want = 1
				}
				if count != want {
					t.Fatalf("r %v cut %v: %v covered %d times, want %d", r, cut, p, count, want)
				}
			}
		}
	}
}

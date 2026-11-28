package ui

import "encoding/binary"

// The blending of a color over the pixels of an RGBA image, several bytes
// at once: each byte in a 16-bit lane of an integer, where
// src*alpha + dst*(255-alpha) + 128 fits (at most 65153), and so does the
// rounding of blend8 that follows. The result is that of blend8 on R, G and
// B, and on A with the source's alpha 255: an opaque pixel stays opaque
// (blend8(255, 255, a) is 255), a transparent one takes the alpha.

// laneMask keeps the low byte of each 16-bit lane
const laneMask = 0x00FF00FF00FF00FF

// laneHalf is the 128 of blend8 in every lane
const laneHalf = 0x0080008000800080

// blendLanes blends the source's part sa (color * alpha + laneHalf in the
// lanes) over the lanes d with the inverse alpha ia (255 - alpha)
func blendLanes(sa, d, ia uint64) uint64 {
	v := sa + d*ia
	v += (v >> 8) & laneMask
	return (v >> 8) & laneMask
}

// rowBlend is a color with an alpha to blend over rows of pixels two at a
// time: of 8 bytes, R and B in the lanes of one uint64, G and A in the
// lanes of another
type rowBlend struct {
	rb, ga uint64 // the source's parts: color * alpha + laneHalf
	ia     uint64 // 255 - alpha
}

// newRowBlend is the blending of the straight color with the alpha
func newRowBlend(r, g, b, alpha uint32) rowBlend {
	a := uint64(alpha)
	return rowBlend{
		rb: (uint64(r)|uint64(b)<<16|uint64(r)<<32|uint64(b)<<48)*a + laneHalf,
		ga: (uint64(g)|255<<16|uint64(g)<<32|255<<48)*a + laneHalf,
		ia: uint64(255 - alpha),
	}
}

// over blends the color over the row of whole pixels, as blend8 on each
// byte (and 255 for the alpha's source)
func (k rowBlend) over(row []byte) {
	i := 0
	for ; i+8 <= len(row); i += 8 {
		x := binary.LittleEndian.Uint64(row[i:])
		rb := blendLanes(k.rb, x&laneMask, k.ia)
		ga := blendLanes(k.ga, (x>>8)&laneMask, k.ia)
		binary.LittleEndian.PutUint64(row[i:], rb|ga<<8)
	}
	if i+4 <= len(row) {
		x := uint64(binary.LittleEndian.Uint32(row[i:]))
		rb := blendLanes(k.rb, x&laneMask, k.ia)
		ga := blendLanes(k.ga, (x>>8)&laneMask, k.ia)
		binary.LittleEndian.PutUint32(row[i:], uint32(rb|ga<<8))
	}
}

// mixPixel blends the color over the pixel (R in the low byte) with the
// alpha k, as blend8 on each byte (and 255 for the alpha's source): rb is
// the color's R | B<<16, ga its G | 255<<16. Two lanes of 16 bits in each
// uint32: a lane takes at most 65407, the upper one fits too.
func mixPixel(p, rb, ga, k uint32) uint32 {
	ik := 255 - k
	vrb := rb*k + 0x00800080 + (p&0x00FF00FF)*ik
	vrb += (vrb >> 8) & 0x00FF00FF
	vga := ga*k + 0x00800080 + ((p>>8)&0x00FF00FF)*ik
	vga += (vga >> 8) & 0x00FF00FF
	return (vrb>>8)&0x00FF00FF | vga&0xFF00FF00
}

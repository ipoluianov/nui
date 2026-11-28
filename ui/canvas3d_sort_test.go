package ui

import (
	"cmp"
	"math"
	"math/rand"
	"sort"
	"testing"
)

// The translucent triangles come from the far to the near, those as far in
// the order they were added: the same as a stable sort, over several frames
// (the buffers are reused)
func TestSortTranslucent(t *testing.T) {
	rnd := rand.New(rand.NewSource(1))
	r := NewRenderer3D()
	for _, n := range []int{0, 1, 2, 17, 5000, 300} {
		r.trans = r.trans[:0]
		for i := 0; i < n; i++ {
			// Few depths, so many are as far
			r.trans = append(r.trans, rTri{v: [3]int32{int32(i)}, sortKey: float32(rnd.Intn(20))})
		}
		want := append([]rTri(nil), r.trans...)
		sort.SliceStable(want, func(i, j int) bool { return want[i].sortKey > want[j].sortKey })
		r.sortTranslucent()
		if len(r.trans) != n {
			t.Fatalf("n = %d: %d triangles after sorting", n, len(r.trans))
		}
		for i := range want {
			if r.trans[i] != want[i] {
				t.Fatalf("n = %d: at %d triangle %d (key %g), want %d (key %g)", n, i,
					r.trans[i].v[0], r.trans[i].sortKey, want[i].v[0], want[i].sortKey)
			}
		}
	}
}

// BenchmarkSortTranslucent: the triangles of 100 000 translucent lines
func BenchmarkSortTranslucent(b *testing.B) {
	rnd := rand.New(rand.NewSource(1))
	src := make([]rTri, 200000)
	for i := range src {
		src[i].sortKey = rnd.Float32()
	}
	r := NewRenderer3D()
	for b.Loop() {
		r.trans = append(r.trans[:0], src...)
		r.sortTranslucent()
	}
}

// Many triangles (sorted by their key's bytes) come in the same order as by
// the comparison: from the far, as far in the order added, NaN last, -0 as
// 0, over frames reusing the buffers
func TestSortTranslucentMany(t *testing.T) {
	rnd := rand.New(rand.NewSource(2))
	r := NewRenderer3D()
	specials := []float32{float32(math.NaN()), float32(math.Copysign(0, -1)), 0, float32(math.Inf(1)), float32(math.Inf(-1)), -1, 1, 1e-40, -1e-40}
	for _, n := range []int{512, 513, 3000, 20000, 700, 5000} {
		r.trans = r.trans[:0]
		for i := 0; i < n; i++ {
			var k float32
			switch rnd.Intn(4) {
			case 0:
				k = specials[rnd.Intn(len(specials))]
			case 1:
				k = float32(rnd.Intn(30) - 15)
			default:
				k = float32(rnd.NormFloat64() * 100)
			}
			r.trans = append(r.trans, rTri{v: [3]int32{int32(i)}, sortKey: k})
		}
		want := append([]rTri(nil), r.trans...)
		sort.SliceStable(want, func(i, j int) bool { return cmp.Compare(want[i].sortKey, want[j].sortKey) > 0 })
		r.sortTranslucent()
		for i := range want {
			if r.trans[i].v != want[i].v {
				t.Fatalf("n = %d: at %d triangle %d (key %g), want %d (key %g)", n, i,
					r.trans[i].v[0], r.trans[i].sortKey, want[i].v[0], want[i].sortKey)
			}
		}
	}
}

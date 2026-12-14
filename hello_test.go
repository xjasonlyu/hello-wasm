package hello

import (
	"math"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

// recoverErr runs f and returns the error it panics with, or nil.
func recoverErr(f func()) (err error) {
	defer func() { err, _ = recover().(error) }()
	f()
	return nil
}

func TestHello(t *testing.T) {
	// The module prints to the real stdout, set in init, so go test can't
	// capture it; run with -v to see it.
	Hello("Gopher")
}

func TestAdd(t *testing.T) {
	tests := []struct{ a, b, want int32 }{
		{1, 2, 3},
		{-1, -2, -3},
		{math.MaxInt32, 1, math.MinInt32}, // wraps around like int32 in Go, thanks to -fwrapv
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, Add(tt.a, tt.b), "Add(%d, %d)", tt.a, tt.b)
	}
}

func TestFib(t *testing.T) {
	tests := []struct{ n, want int64 }{
		{0, 0},
		{1, 1},
		{2, 1},
		{10, 55},
		{40, 102334155},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, Fib(tt.n), "Fib(%d)", tt.n)
	}
}

func TestDivide(t *testing.T) {
	tests := []struct{ a, b, want int32 }{
		{7, 2, 3},
		{-7, 2, -3},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, Divide(tt.a, tt.b), "Divide(%d, %d)", tt.a, tt.b)
	}
}

func TestDivideTrap(t *testing.T) {
	tests := []struct {
		a, b int32
		want string
	}{
		{1, 0, "integer divide by zero"},
		{math.MinInt32, -1, "integer overflow"},
	}
	for _, tt := range tests {
		err := recoverErr(func() { Divide(tt.a, tt.b) })
		assert.ErrorContains(t, err, tt.want, "Divide(%d, %d)", tt.a, tt.b)
	}
}

func TestCounter(t *testing.T) {
	// The module is shared by the whole package, so the counter may not start
	// at 1; check that each call adds one.
	first := Counter()
	for i := int32(1); i <= 3; i++ {
		assert.Equal(t, first+i, Counter())
	}
}

func TestSum(t *testing.T) {
	tests := []struct {
		nums []int32
		want int32
	}{
		{nil, 0},
		{[]int32{42}, 42},
		{[]int32{1, 2, 3, 4, 5}, 15},
		{[]int32{-1, 1, -2, 2}, 0},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, Sum(tt.nums), "Sum(%v)", tt.nums)
	}
}

func TestReverse(t *testing.T) {
	tests := []struct{ nums, want []int32 }{
		{nil, nil},
		{[]int32{1}, []int32{1}},
		{[]int32{1, 2, 3, 4}, []int32{4, 3, 2, 1}},
		{[]int32{1, 2, 3, 4, 5}, []int32{5, 4, 3, 2, 1}},
	}
	for _, tt := range tests {
		got := slices.Clone(tt.nums)
		Reverse(got)
		assert.Equal(t, tt.want, got, "Reverse(%v)", tt.nums)
	}
}

func TestMove(t *testing.T) {
	tests := []struct {
		p      Point
		dx, dy int32
		want   Point
	}{
		{Point{0, 0}, 0, 0, Point{0, 0}},
		{Point{1, 2}, 3, 4, Point{4, 6}},
		{Point{1, 2}, -3, -4, Point{-2, -2}},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, Move(tt.p, tt.dx, tt.dy), "Move(%+v, %d, %d)", tt.p, tt.dx, tt.dy)
	}
}

// Pure Go versions of the C functions, for the benchmarks below.

func goAdd(a, b int32) int32 {
	return a + b
}

func goFib(n int64) int64 {
	if n < 2 {
		return n
	}
	return goFib(n-1) + goFib(n-2)
}

func goSum(nums []int32) int32 {
	var s int32
	for _, n := range nums {
		s += n
	}
	return s
}

func goReverse(nums []int32) {
	slices.Reverse(nums)
}

func goMove(p Point, dx, dy int32) Point {
	p.X += dx
	p.Y += dy
	return p
}

func makeNums(n int) []int32 {
	nums := make([]int32, n)
	for i := range nums {
		nums[i] = int32(i)
	}
	return nums
}

func BenchmarkAdd(b *testing.B) {
	b.Run("Go", func(b *testing.B) {
		for b.Loop() {
			goAdd(1, 2)
		}
	})
	b.Run("Wasm", func(b *testing.B) {
		for b.Loop() {
			Add(1, 2)
		}
	})
}

func BenchmarkFib(b *testing.B) {
	b.Run("Go", func(b *testing.B) {
		for b.Loop() {
			goFib(20)
		}
	})
	b.Run("Wasm", func(b *testing.B) {
		for b.Loop() {
			Fib(20)
		}
	})
}

func BenchmarkSum(b *testing.B) {
	nums := makeNums(1000)
	b.Run("Go", func(b *testing.B) {
		for b.Loop() {
			goSum(nums)
		}
	})
	b.Run("Wasm", func(b *testing.B) {
		for b.Loop() {
			Sum(nums)
		}
	})
}

func BenchmarkReverse(b *testing.B) {
	nums := makeNums(1000)
	b.Run("Go", func(b *testing.B) {
		for b.Loop() {
			goReverse(nums)
		}
	})
	b.Run("Wasm", func(b *testing.B) {
		for b.Loop() {
			Reverse(nums)
		}
	})
}

func BenchmarkMove(b *testing.B) {
	p := Point{1, 2}
	b.Run("Go", func(b *testing.B) {
		for b.Loop() {
			goMove(p, 3, 4)
		}
	})
	b.Run("Wasm", func(b *testing.B) {
		for b.Loop() {
			Move(p, 3, 4)
		}
	})
}

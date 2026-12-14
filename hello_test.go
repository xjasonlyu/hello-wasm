package hello

import (
	"math"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newHello(t testing.TB) *Hello {
	t.Helper()
	h, err := NewHello()
	require.NoError(t, err)
	t.Cleanup(func() { h.Close() })
	return h
}

func ExampleHello_Hello() {
	// Create the module here, not in a shared helper: NewHello wires wasm's
	// stdout to os.Stdout as it is now, which go test redirects for examples.
	h, err := NewHello()
	if err != nil {
		panic(err)
	}
	defer h.Close()

	h.Hello("Gopher")
	// Output: Hello Gopher from C!
}

func TestAdd(t *testing.T) {
	h := newHello(t)
	tests := []struct{ a, b, want int32 }{
		{1, 2, 3},
		{-1, -2, -3},
		{math.MaxInt32, 1, math.MinInt32}, // wraps around, like int32 in Go
	}
	for _, tt := range tests {
		got, err := h.Add(tt.a, tt.b)
		require.NoError(t, err)
		assert.Equal(t, tt.want, got, "Add(%d, %d)", tt.a, tt.b)
	}
}

func TestFib(t *testing.T) {
	h := newHello(t)
	tests := []struct{ n, want int64 }{
		{0, 0},
		{1, 1},
		{2, 1},
		{10, 55},
		{40, 102334155},
	}
	for _, tt := range tests {
		got, err := h.Fib(tt.n)
		require.NoError(t, err)
		assert.Equal(t, tt.want, got, "Fib(%d)", tt.n)
	}
}

func TestDivide(t *testing.T) {
	h := newHello(t)
	tests := []struct{ a, b, want int32 }{
		{7, 2, 3},
		{-7, 2, -3},
	}
	for _, tt := range tests {
		got, err := h.Divide(tt.a, tt.b)
		require.NoError(t, err)
		assert.Equal(t, tt.want, got, "Divide(%d, %d)", tt.a, tt.b)
	}
}

func TestDivideByZero(t *testing.T) {
	// Use a fresh instance: after a trap the module's state may be broken.
	h := newHello(t)
	_, err := h.Divide(1, 0)
	assert.ErrorContains(t, err, "integer divide by zero")
}

func TestCounter(t *testing.T) {
	h := newHello(t)
	for want := int32(1); want <= 3; want++ {
		got, err := h.Counter()
		require.NoError(t, err)
		assert.Equal(t, want, got)
	}

	// Each instance has its own state, so a new one starts from 1 again.
	got, err := newHello(t).Counter()
	require.NoError(t, err)
	assert.Equal(t, int32(1), got)
}

func TestSum(t *testing.T) {
	h := newHello(t)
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
		got, err := h.Sum(tt.nums)
		require.NoError(t, err)
		assert.Equal(t, tt.want, got, "Sum(%v)", tt.nums)
	}
}

func TestReverse(t *testing.T) {
	h := newHello(t)
	tests := []struct{ nums, want []int32 }{
		{nil, nil},
		{[]int32{1}, []int32{1}},
		{[]int32{1, 2, 3, 4}, []int32{4, 3, 2, 1}},
		{[]int32{1, 2, 3, 4, 5}, []int32{5, 4, 3, 2, 1}},
	}
	for _, tt := range tests {
		got := slices.Clone(tt.nums)
		require.NoError(t, h.Reverse(got))
		assert.Equal(t, tt.want, got, "Reverse(%v)", tt.nums)
	}
}

func TestMove(t *testing.T) {
	h := newHello(t)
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
		got, err := h.Move(tt.p, tt.dx, tt.dy)
		require.NoError(t, err)
		assert.Equal(t, tt.want, got, "Move(%+v, %d, %d)", tt.p, tt.dx, tt.dy)
	}
}

// Pure Go versions of the functions in hello.c, to benchmark against.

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
	h := newHello(b)
	b.Run("Go", func(b *testing.B) {
		for b.Loop() {
			goAdd(1, 2)
		}
	})
	b.Run("Wasm", func(b *testing.B) {
		for b.Loop() {
			h.Add(1, 2)
		}
	})
}

func BenchmarkFib(b *testing.B) {
	h := newHello(b)
	b.Run("Go", func(b *testing.B) {
		for b.Loop() {
			goFib(20)
		}
	})
	b.Run("Wasm", func(b *testing.B) {
		for b.Loop() {
			h.Fib(20)
		}
	})
}

func BenchmarkSum(b *testing.B) {
	h := newHello(b)
	nums := makeNums(1000)
	b.Run("Go", func(b *testing.B) {
		for b.Loop() {
			goSum(nums)
		}
	})
	b.Run("Wasm", func(b *testing.B) {
		for b.Loop() {
			h.Sum(nums)
		}
	})
}

func BenchmarkReverse(b *testing.B) {
	h := newHello(b)
	nums := makeNums(1000)
	b.Run("Go", func(b *testing.B) {
		for b.Loop() {
			goReverse(nums)
		}
	})
	b.Run("Wasm", func(b *testing.B) {
		for b.Loop() {
			h.Reverse(nums)
		}
	})
}

func BenchmarkMove(b *testing.B) {
	h := newHello(b)
	p := Point{1, 2}
	b.Run("Go", func(b *testing.B) {
		for b.Loop() {
			goMove(p, 3, 4)
		}
	})
	b.Run("Wasm", func(b *testing.B) {
		for b.Loop() {
			h.Move(p, 3, 4)
		}
	})
}

package hello

import (
	"math"
	"slices"
	"testing"
)

func newHello(t *testing.T) *Hello {
	t.Helper()
	h, err := NewHello()
	if err != nil {
		t.Fatal(err)
	}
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
		if err != nil {
			t.Fatal(err)
		}
		if got != tt.want {
			t.Errorf("Add(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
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
		if err != nil {
			t.Fatal(err)
		}
		if got != tt.want {
			t.Errorf("Fib(%d) = %d, want %d", tt.n, got, tt.want)
		}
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
		if err != nil {
			t.Fatal(err)
		}
		if got != tt.want {
			t.Errorf("Divide(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestDivideByZero(t *testing.T) {
	// Use a fresh instance: after a trap the module's state may be broken.
	h := newHello(t)
	if _, err := h.Divide(1, 0); err == nil {
		t.Fatal("Divide(1, 0) returned no error")
	} else {
		t.Log(err)
	}
}

func TestCounter(t *testing.T) {
	h := newHello(t)
	for want := int32(1); want <= 3; want++ {
		got, err := h.Counter()
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("Counter() = %d, want %d", got, want)
		}
	}

	// Each instance has its own state, so a new one starts from 1 again.
	got, err := newHello(t).Counter()
	if err != nil {
		t.Fatal(err)
	}
	if got != 1 {
		t.Errorf("Counter() on a new instance = %d, want 1", got)
	}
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
		if err != nil {
			t.Fatal(err)
		}
		if got != tt.want {
			t.Errorf("Sum(%v) = %d, want %d", tt.nums, got, tt.want)
		}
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
		if err := h.Reverse(got); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("Reverse(%v) = %v, want %v", tt.nums, got, tt.want)
		}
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
		if err != nil {
			t.Fatal(err)
		}
		if got != tt.want {
			t.Errorf("Move(%+v, %d, %d) = %+v, want %+v", tt.p, tt.dx, tt.dy, got, tt.want)
		}
	}
}

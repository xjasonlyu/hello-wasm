package hello

import (
	"slices"
	"testing"
)

// Pure Go versions of the functions in hello.c.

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

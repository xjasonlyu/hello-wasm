// Package hello exposes the functions of lib/hello.c, compiled to WebAssembly,
// as Go functions. Like the C functions, they don't return errors; they panic
// if a wasm call fails. They are not safe for concurrent use.
package hello

import (
	"context"
	_ "embed"
	"encoding/binary"
	"fmt"
	"os"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

// Built by lib/Makefile: cd lib && make
//
//go:embed lib/hello.wasm
var helloWasm []byte

// exports are the wasm functions this package calls. Keep in sync with EXPORTS in lib/Makefile.
var exports = []string{
	"malloc", "free",
	"hello", "add", "fib", "divide", "counter", "sum", "reverse", "move",
}

var (
	mod   api.Module
	funcs map[string]api.Function
)

func init() {
	ctx := context.Background()
	r := wazero.NewRuntime(ctx)

	// printf in C writes through WASI (fd_write), so the WASI host functions
	// must be registered first.
	if _, err := wasi_snapshot_preview1.Instantiate(ctx, r); err != nil {
		panic(err)
	}

	cfg := wazero.NewModuleConfig().
		WithStdout(os.Stdout).
		WithStderr(os.Stderr).
		// The module has no main, so run _initialize instead to set up libc.
		WithStartFunctions("_initialize")

	var err error
	mod, err = r.InstantiateWithConfig(ctx, helloWasm, cfg)
	if err != nil {
		panic(err)
	}

	// ExportedFunction creates a new call stack every time it's called, so
	// look each function up once here and reuse it.
	funcs = make(map[string]api.Function, len(exports))
	for _, name := range exports {
		f := mod.ExportedFunction(name)
		if f == nil {
			panic(fmt.Errorf("function %q is not exported", name))
		}
		funcs[name] = f
	}
}

// Hello calls hello(name).
func Hello(name string) {
	// C strings end with '\0' but Go strings don't, so append one.
	withBytes(append([]byte(name), 0), func(ptr uint32) {
		call("hello", uint64(ptr))
	})
}

// Add calls add(a, b).
func Add(a, b int32) int32 {
	// wazero passes every wasm value as a uint64, so int32 values go through
	// EncodeI32 and DecodeI32 to keep their sign.
	return api.DecodeI32(call("add", api.EncodeI32(a), api.EncodeI32(b))[0])
}

// Fib calls fib(n).
func Fib(n int64) int64 {
	return int64(call("fib", api.EncodeI64(n))[0])
}

// Divide calls divide(a, b).
func Divide(a, b int32) int32 {
	// Dividing by zero, or MinInt32 by -1, traps in wasm, and the call panics.
	return api.DecodeI32(call("divide", api.EncodeI32(a), api.EncodeI32(b))[0])
}

// Counter calls counter().
func Counter() int32 {
	return api.DecodeI32(call("counter")[0])
}

// Sum calls sum(arr, len).
func Sum(nums []int32) int32 {
	var sum int32
	withBytes(encode(nums), func(ptr uint32) {
		sum = api.DecodeI32(call("sum", uint64(ptr), uint64(len(nums)))[0])
	})
	return sum
}

// Reverse calls reverse(arr, len) and writes the result back into nums.
func Reverse(nums []int32) {
	buf := encode(nums)
	withBytes(buf, func(ptr uint32) {
		call("reverse", uint64(ptr), uint64(len(nums)))
		// C reversed the copy in wasm memory, not nums, so read it back.
		decode(read(ptr, len(buf)), nums)
	})
}

// Point mirrors Point in hello.c. The fields must match in type and order,
// so that Go and C agree on the memory layout.
type Point struct {
	X, Y int32
}

// Move calls move(p, dx, dy).
func Move(p Point, dx, dy int32) Point {
	in := encode(p)
	var res Point
	withBytes(in, func(pPtr uint32) {
		// A wasm function can't take or return a struct, so both go through
		// memory: in wasm, move(p, dx, dy) is really move(retPtr, pPtr, dx, dy),
		// and C writes the returned Point to retPtr.
		withBytes(make([]byte, len(in)), func(retPtr uint32) {
			call("move", uint64(retPtr), uint64(pPtr), api.EncodeI32(dx), api.EncodeI32(dy))
			decode(read(retPtr, len(in)), &res)
		})
	})
	return res
}

// call calls an exported wasm function by name, and panics if it fails.
func call(name string, params ...uint64) []uint64 {
	f, ok := funcs[name]
	if !ok {
		panic(fmt.Errorf("function %q is not in exports", name))
	}
	res, err := f.Call(context.Background(), params...)
	if err != nil {
		panic(err)
	}
	return res
}

// withBytes copies data into wasm memory, calls fn with its address, then
// frees it. wasm functions only take numbers, so this is how strings, slices
// and structs are passed in.
func withBytes(data []byte, fn func(ptr uint32)) {
	ptr := uint32(call("malloc", uint64(len(data)))[0])
	// A failed malloc returns 0, which is still a valid wasm address.
	if ptr == 0 && len(data) > 0 {
		panic(fmt.Errorf("malloc(%d) failed", len(data)))
	}
	if !mod.Memory().Write(ptr, data) {
		panic(fmt.Errorf("write %d bytes at %#x: out of range", len(data), ptr))
	}
	fn(ptr)
	// Don't defer this: if fn panicked, the module may be broken, and calling
	// free could panic again and hide the original error.
	call("free", uint64(ptr))
}

// read returns n bytes of wasm memory at ptr. It's a view, not a copy, so
// decode it before the memory is freed.
func read(ptr uint32, n int) []byte {
	b, ok := mod.Memory().Read(ptr, uint32(n))
	if !ok {
		panic(fmt.Errorf("read %d bytes at %#x: out of range", n, ptr))
	}
	return b
}

// encode returns v as the bytes C sees in wasm memory, which is little-endian.
func encode(v any) []byte {
	b, err := binary.Append(nil, binary.LittleEndian, v)
	if err != nil {
		panic(err)
	}
	return b
}

// decode copies b into v, the reverse of encode.
func decode(b []byte, v any) {
	if _, err := binary.Decode(b, binary.LittleEndian, v); err != nil {
		panic(err)
	}
}
